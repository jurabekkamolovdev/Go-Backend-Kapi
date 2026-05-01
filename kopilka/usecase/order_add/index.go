package orderadd

import (
	"errors"
	"fmt"
	OrderAddRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"
	"kapilka/kopilka/store/models/request/kapilka_request"
	request "kapilka/kopilka/store/models/request/regos_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"
	paymereceipts "kapilka/payme/request/receipts"
	receiptsresponse "kapilka/payme/response/receipts"
	"kapilka/regos/regos_api"
	delivery "kapilka/yandex"
	claimscreate "kapilka/yandex/models/request/create_order"
	response "kapilka/yandex/models/response/check_price"
	config "kapilka/yandex/yandex_config"
	"strconv"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrderAddUseCase struct {
	OrderAddUseCase OrderAddRepository.OrderAddRepositoryInterface
}

type YandexResponses struct {
	price *response.CheckPriceResponse
	claimorder *claimscreate.OrderRequest

}

type PaymentMethod int

const (
    Cash PaymentMethod = iota
    Card
)

// Метод для конвертации в строку, как требует Яндекс
func (p PaymentMethod) String() string {
    switch p {
    case Cash:
        return "cash"
    case Card:
        return "card"
    default:
        return "cash" // дефолт
    }
}

func NewOrderAddUseCase(orderRepository OrderAddRepository.OrderAddRepositoryInterface) interfaces.OrderAddUseCaseInterface {
	return &OrderAddUseCase{
		OrderAddUseCase: orderRepository,
	}
}

func (o *OrderAddUseCase) OrderAdd(deviceID uuid.UUID, userID uint, req *kapilka_request.OrderAddRequest) (*kapilka_response.Orders, error) {
	// 1. Получаем данные корзины, пользователя и адрес
	result, err := o.GetData(deviceID, userID, req)
	if err != nil {
		return nil, err
	}
	// 2. Создаём заказ со статусом draft
	order := &models.Orders{
		UserID: userID,
		Status: "draft",
		Amount: result.Cart.Amount,
		CreatedAt: time.Now(),
	}
	if err := o.OrderAddUseCase.OrderAdd(order); err != nil {
		return nil, err
	}
	// 3. Попробуем пройти интеграции
	var pm PaymentMethod
	var check *receiptsresponse.ReceiptResponse
	var pMethod *models.PaymentMethod
	if req.PaymentMethodID > 0 {
		pm = Card
		pMethod, err = o.OrderAddUseCase.GetPaymentMethod(req.PaymentMethodID, userID)
		if err != nil {
			return nil, err
		}
		check, err = paymereceipts.ReceiptsPayme(result)
		if err != nil {
			// Если ошибка на Payme → отменяем заказ
			order.Status = "canceled"
			if err := o.OrderAddUseCase.UpdateOrderStatus(order.ID, order.Status); err != nil {
				return nil, err
			}
		}
	}else {
		pm = Cash
	}

	// 4. Создаём заказ в Регос
	regosResp, err := WorkWithRegos(result)
	if err != nil {
		order.Status = "canceled"
		o.OrderAddUseCase.UpdateOrderStatus(order.ID, order.Status)
		return nil, err
	}
	// 5. Создаём заявку Яндекс
	y, err := YandexDelivery(result, pm.String())
	if err != nil {
		order.Status = "canceled"
		o.OrderAddUseCase.UpdateOrderStatus(order.ID, order.Status)
		return nil, err
	}
	// 6. Сохраняем позиции заказа
	_, err = o.OrderSave(order, result, regosResp)
	if err != nil {
		order.Status = "canceled"
		o.OrderAddUseCase.UpdateOrderStatus(order.ID, order.Status)
		return nil, err
	}

	// 7. Если всё успешно → переводим заказ в статус new
	order.Status = "new"
	if err := o.OrderAddUseCase.UpdateOrderStatus(order.ID, order.Status); err != nil {
		return nil, err
	}
	switch pm {
	case Card:
		if pMethod == nil {
			return nil, fmt.Errorf("payment method not found for card")
		}
		if err := paymereceipts.ReceiptsPay(check.ID, pMethod.Token); err != nil {
			return nil, err
		}
	case Cash:
		fmt.Println("Payment with cash — skipping online payment")
	}
	if err := o.OrderAddUseCase.DeleteItemsFromCart(result.CartItems); err != nil {
		return nil, err
	}
	// 8. Возвращаем финальный ответ
	resp := &kapilka_response.Orders{
		ID: order.ID,
		UserID: userID,
		DeliveryAmount: SToInt(y.price.Price),
		Status: order.Status,
		Amount: order.Amount,
		CreatedAt: order.CreatedAt.Unix(),
	}

	return resp, nil
}

func YandexDelivery(result *models.Answers, p string) (*YandexResponses, error) {
	dt, err := delivery.DeliveryTariffRequest()
	if err != nil {
		return nil, err
	}
	price, err := delivery.CheckPrice(result.CartItems, result.Address, result.Items) // здесь тоже нужно передать cartItems
	if err != nil {
		return nil, err
	}
	customer := ConvertToYandexClaim(result.CartItems, result.Items, result.Address, result.User, dt.AvailableTariffs[0].Name, p)
	err = delivery.DeliveryRequest(customer)
	if err != nil {
		return nil, err
	}
	r := &YandexResponses{
		price: price,
		claimorder: customer,
	}
	return r, nil
}

func ConvertToYandexClaim(cartItems []*models.CartItems, items []*models.Items, addr *models.Addresses, user *models.User, taxiClass, p string) *claimscreate.OrderRequest {
    conf := config.NewClient()

    // Создаём мапу для быстрого доступа к товарам по ID
    itemsMap := make(map[uint]*models.Items)
    for _, item := range items {
        itemsMap[item.ID] = item
    }

    // Формируем товары с правильным количеством из корзины
    var yItems []claimscreate.Item
    for _, cartItem := range cartItems {
        item := itemsMap[cartItem.ItemID]
        if item == nil {
            continue // пропускаем если товар не найден
        }
        if item.NameRu == "" {
			item.NameRu = "abc"
		}
		if item.Price == 0 {
			item.Price = 10
		}
        yItems = append(yItems, claimscreate.Item{
            Title:         item.NameRu,
            Quantity:      int64(cartItem.Quantity),
            CostValue:     FtoS(item.Price),
            CostCurrency:  "UZS",
            PickupPoint:   0,
            DropoffPoint:  1,
            Fiscalization: claimscreate.Fiscalization{
                Article:     "1",
                ItemType:    "product",
                SupplierINN: "3065341380",
            },
        })
    }

    // Остальной код без изменений...
	source := claimscreate.RoutePoint{
		PointID:       0,
		Type:          "source",
		VisitOrder:    1,
		SkipConfirmation: true,
		ExternalOrderID:  "1",
		Address: claimscreate.Address{
			Fullname:    conf.Address,
			Coordinates: []float64{conf.Long, conf.Lat},
		},
		Contact: claimscreate.Contact{
			Name:  "Kopilka Магазин",
			Phone: "+998914029950",
			Email: "admin@dastyor-tech.uz",
		},
	}

	// ✅ добавляем поля только для наличной оплаты
	if p == "cash" {
		source.PaymentOnDelivery = &claimscreate.PaymentMethodInfo{
			PaymentMethod: p,
		}
		source.Buyout = &claimscreate.PaymentMethodInfo{
			PaymentMethod: "cash",
		}
	}


    dest := claimscreate.RoutePoint{
        PointID:       1,
        Type:          "destination",
        VisitOrder:    2,
        SkipConfirmation: true,
        ExternalOrderID:  "1",
        Address: claimscreate.Address{
            Fullname: addr.Address,
            Coordinates: []float64{addr.Long, addr.Lat},
        },
        Contact: claimscreate.Contact{
            Name:  user.FirstName,
            Phone: user.Phone,
        },
    }

	if p == "cash" {
		dest.PaymentOnDelivery = &claimscreate.PaymentMethodInfo{
			PaymentMethod: p,
		}
	}

    return &claimscreate.OrderRequest{
        ClientRequirements: claimscreate.ClientRequirements{
            TaxiClass: taxiClass,
        },
        Items:       yItems,
        RoutePoints: []claimscreate.RoutePoint{source, dest},
    }
}

func FtoS(f float64) string {
	s := strconv.FormatFloat(f, 'f', 2, 64)
	return s
}

func SToInt(s string) int64 {
	i64, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0
	}
	return i64
}

func (o *OrderAddUseCase) GetData(deviceID uuid.UUID, userID uint, req *kapilka_request.OrderAddRequest) (*models.Answers, error) {
	cart, err := o.OrderAddUseCase.GetCartByDeviceID(deviceID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}else if err != nil {
		return nil, err
	}

	cartItems, err := o.OrderAddUseCase.GetCartItems(cart.ID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	} else if err != nil {
		return nil, err
	}
	var id []uint
	for _, val := range cartItems {
		id = append(id, val.ItemID)
	}
	items, err := o.OrderAddUseCase.GetItemsByID(id)
	if err != nil {
		return nil, err
	}
	user, err := o.OrderAddUseCase.GetUserByID(userID)
	if err != nil {
		return nil, err
	}
	address, err := o.OrderAddUseCase.GetAddressByID(req.AddressID)
	if err != nil {
		return nil, err
	}
	result := &models.Answers{
		Cart: cart,
		CartItems: cartItems,
		Items: items,
		User: user,
		Address: address,
	}
	return result, nil
}

func WorkWithRegos(r *models.Answers) (*regos_api.RegosResponse, error) {
	var regos []*request.Operations
	for _, val := range r.CartItems {
		regos = append(regos, &request.Operations{
			ItemID: int64(val.ItemID),
			Quantity: int64(val.Quantity),
			Price: int64(val.Amount),
		})
	}
	oc := &request.OrderCreate{
		Document: request.Document{
			Date: time.Now().Unix(),
			FromID: 1,
			PriceTypeID: 1,
			CustomerID: int64(r.User.CustomerID),
			Address: r.Address.Address,
			Location: request.Location{
				Latitude: r.Address.Lat,
				Longitude: r.Address.Long,
			},
		},
		Operations: regos,
	}
	result, err := regos_api.CreateOrderInRegos(oc)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (o *OrderAddUseCase) OrderSave(order *models.Orders, r *models.Answers, regos *regos_api.RegosResponse) (*models.Orders, error) {
	var orders []*models.OrderOperations
	for _, val := range r.CartItems {
		orders = append(orders, &models.OrderOperations{
			OrderID: order.ID,
			ItemID: val.ItemID,
			Quantity: val.Quantity,
			Amount: uint(val.Amount),
			NewID: regos.Result.NewID,
		})
	}
	if err := o.OrderAddUseCase.CreateOrders(orders); err != nil {
		return nil, err
	}
	return order, nil
}

func (o *OrderAddUseCase) CreateOrder(r *models.Answers, userID uint, regos *regos_api.RegosResponse, y *YandexResponses) (*models.Orders, error) {
	order := &models.Orders{
		UserID: userID,
		DeliveryAmount: SToInt(y.price.Price),
		Status: "new",
		Amount: r.Cart.Amount,
		CreatedAt: time.Now(),
	}

	if err := o.OrderAddUseCase.OrderAdd(order); err != nil {
		return nil, err
	}
	return order, nil
}