package cartitemadd

import (
	"errors"
	CartItemAddRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CartItemUseCase struct {
	CartItemUseCase CartItemAddRepository.CartItemAddRepositoryInterface
}

func NewCartItemAddUseCase(cartItemRepository CartItemAddRepository.CartItemAddRepositoryInterface) interfaces.CartItemAddUseCaseInterface {
	return &CartItemUseCase{
		CartItemUseCase: cartItemRepository,
	}
}

func (c *CartItemUseCase) CartItemAdd(cartItem *kapilka_request.CartItemAddRequest, deviceID uuid.UUID) (*kapilka_response.CartItems, error) {
	cart, err := c.CartItemUseCase.GetCart(deviceID)
	if err != nil {
		return nil, err
	}
	resp, err := c.CartItemUseCase.Check(cart.ID, cartItem.ItemID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		req := &models.CartItems{
			ItemID: uint(cartItem.ItemID),
			Quantity: cartItem.Quantity,
			CartID: cart.ID,
			Amount: 0,
		}
		if resp, err = c.CartItemUseCase.CartItemAdd(req); err != nil {
			return nil, err
		}
	}
	item, err := c.CartItemUseCase.GetItemByID(resp.ItemID)
	if err != nil {
		return nil, err
	}
	items := &kapilka_response.CartItems{
		ID:     resp.ID,
		CartID: resp.CartID,
		Items: kapilka_response.Items{
			ID:              item.ID,
			GroupID:         item.GroupID,
			SKU:             item.SKU,
			Articul:         item.Articul,
			Price:           item.Price,
			DiscountPrice:   item.DiscountPrice,
			DiscountPercent: item.DiscountPercent,
			Name:            item.Name,
			NameRu:          item.NameRu,
			NameUz:          item.NameUz,
			NameEn:          item.NameEn,
			IMG:             item.IMG,
			Description:     item.Description,
			Unit:            item.Unit,
			UnitType:        item.UnitType,
			Stock:           item.Stock,
		},
		Quantity: resp.Quantity,
		Amount:   resp.Amount,
	}
	return items, err
}