package addressget

import (
	AddressGetRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"
)

type AddressGetUseCase struct {
	AddressGetUseCase AddressGetRepository.AddressGetRepositoryInterface
}

func NewAddressGetUseCase(address AddressGetRepository.AddressGetRepositoryInterface) interfaces.AddressGetUseCaseInterface {
	return &AddressGetUseCase{
		AddressGetUseCase: address,
	}
}

func (a *AddressGetUseCase) AddressGet(ID uint, req *kapilka_request.DeliveryAddressGet) ([]*kapilka_response.DeliveryAddress, int64, error) {
	if req.Limit < 1 || req.Limit > 100 {
		req.Limit = 10
	}
	resp, err := a.AddressGetUseCase.AddressGet(ID, req.Offset, req.Limit)
	if err != nil {
		return nil, 0, err
	}
	total, err := a.AddressGetUseCase.Count()
	if err != nil {
		return nil, 0, err
	}
	var response []*kapilka_response.DeliveryAddress
	for _, val := range resp {
		response = append(response, &kapilka_response.DeliveryAddress{
			ID: val.ID,
			Title: val.Title,
			Address: val.Address,
		})
	}
	return response, total, nil
}