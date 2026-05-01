package cartitemget

import (
	CartItemRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"

	"github.com/google/uuid"
)

type CartItemGetUseCase struct {
	CartItemGetUseCase CartItemRepository.CartItemGetRepositoryInterface
}

func NewCartItemGetUseCase(cartItemGet CartItemRepository.CartItemGetRepositoryInterface) interfaces.CartItemGetUseCaseInterface {
	return &CartItemGetUseCase{
		CartItemGetUseCase: cartItemGet,
	}
}

func (c *CartItemGetUseCase) CartItemGet(deviceID uuid.UUID) ([]*kapilka_response.CartItems, error) {
	cart, err := c.CartItemGetUseCase.GetCart(deviceID)
	if err != nil {
		return nil, err
	}
	resp, err := c.CartItemGetUseCase.CartItemGet(cart.ID)
	if err != nil {
		return nil, err
	}
	var id []uint
	for _, val := range resp {
		id = append(id, val.ItemID)
	}
	items, err := c.CartItemGetUseCase.GetItemsByID(id)
	if err != nil {
		return nil, err
	}
	// Сделаем карту для быстрого поиска по ItemID
	itemsMap := make(map[uint]*models.Items)
	for _, item := range items {
		itemsMap[item.ID] = item
	}

	var cartItems []*kapilka_response.CartItems
	for _, val := range resp {
		itemModel := itemsMap[val.ItemID]
		if itemModel == nil {
			continue // на случай, если товар не найден
		}

		cartItems = append(cartItems, &kapilka_response.CartItems{
			ID:     val.ID,
			CartID: val.CartID,
			Items: kapilka_response.Items{ // Конвертация из models.Items в kapilka_response.Items
				ID:    itemModel.ID,
				Name:  itemModel.Name,
				Price: itemModel.Price,
				// добавьте другие поля, которые нужны
			},
			Quantity: val.Quantity,
			Amount:   val.Amount,
		})
	}
	return cartItems, nil
}