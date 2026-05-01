package orderoperationget

import (
	"errors"
	OrderOperationGetRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"

	"gorm.io/gorm"
)

type OrderOperationUseCase struct {
	OrderOperationUseCase OrderOperationGetRepository.OrderOperationGetRepositoryInterface
}

func NewOrderOperationUseCase(orderOperationRepository OrderOperationGetRepository.OrderOperationGetRepositoryInterface) interfaces.OrderOperationGetUseCaseInterface {
	return &OrderOperationUseCase{
		OrderOperationUseCase: orderOperationRepository,
	}
}

func (o *OrderOperationUseCase) OrderOperationGet(req *kapilka_request.OrderOperationsRequest, userID uint) ([]*kapilka_response.OrderOperations, int64, error) {
	orders, err := o.OrderOperationUseCase.CheckOrder(req.OrderID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, 0, err
	}else if err != nil {
		return nil, 0, err
	}
	orderOperations, err := o.OrderOperationUseCase.OrderOperationGet(orders.ID, req.Limit, req.Offset)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, 0, err
	}else if err != nil {
		return nil, 0, err
	}
	total, err := o.OrderOperationUseCase.Count()
	if err != nil {
		return nil, 0, err
	}

	var resp []*kapilka_response.OrderOperations
	for _, val := range orderOperations {
		resp = append(resp, &kapilka_response.OrderOperations{
			ID: val.ID,
			OrderID: val.OrderID,
			ItemID: val.ItemID,
			Quantity: val.Quantity,
			Amount: val.Amount,
		})
	}
	return resp, total, nil
}