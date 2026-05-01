package orderget

import (
	"errors"
	OrderGetRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"

	"gorm.io/gorm"
)


type OrderGetUseCase struct {
	OrderGetUseCase OrderGetRepository.OrderGetRepositoryInterface
}

func NewOrderGetUseCase(orderRepository OrderGetRepository.OrderGetRepositoryInterface) interfaces.OrderGetUseCaseInterface {
	return &OrderGetUseCase{
		OrderGetUseCase: orderRepository,
	}
}

func (o *OrderGetUseCase) OrderGet(req *kapilka_request.OrderGetRequest, userID uint) ([]*kapilka_response.Orders, int64, error) {
	if req.Limit <= 1 {
		req.Limit = 10
	}
	orders, err := o.OrderGetUseCase.OrderGet(userID, req.Limit, req.Offset)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, 0, err
	}else if err != nil {
		return nil, 0, err
	}
	total, err := o.OrderGetUseCase.Count()
	if err != nil {
		return nil, 0, err
	}
	var resp []*kapilka_response.Orders
	for _, val := range orders {
		resp = append(resp, &kapilka_response.Orders{
			ID: val.ID,
			UserID: val.UserID,
			DeliveryAmount: val.DeliveryAmount,
			Status: val.Status,
			Amount: val.Amount,
			CreatedAt: val.CreatedAt.Unix(),
		})
	}
	return resp, total, nil
}