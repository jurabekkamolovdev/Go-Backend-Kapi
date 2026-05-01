package cartget

import (
	"errors"
	CartGetRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CartUseCase struct {
	CartUseCase CartGetRepository.CartGetRepositoryInterface
}

func NewCartGetUseCase(cartRepository CartGetRepository.CartGetRepositoryInterface) interfaces.CartGetUseCaseInterface {
	return &CartUseCase{
		CartUseCase: cartRepository,
	}
}

func (c *CartUseCase) CartGet(deviceID uuid.UUID) (*kapilka_response.Carts, error) {
	cart, err := c.CartUseCase.CartGet(deviceID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		cart = &models.Carts{
			DeviceID: deviceID,
		}
		if err := c.CartUseCase.InitCart(cart); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	
	resp := &kapilka_response.Carts{
		ID: cart.ID,
		DeviceID: cart.DeviceID,
		Amount: cart.Amount,
		CreatedAt: cart.CreatedAt.Unix(),
	}
	return resp, nil
}