package addressadd

import (
	"fmt"
	AddressAddRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"
)

type AddressAddUseCase struct {
	AddressAddUseCase AddressAddRepository.AddressAddRepositoryInterface
}

func NewAddressAddUseCase(address AddressAddRepository.AddressAddRepositoryInterface) interfaces.AddressAddUseCaseInterface {
	return &AddressAddUseCase{
		AddressAddUseCase: address,
	}
}

func (a *AddressAddUseCase) AddressAdd(ID uint, address *kapilka_request.DeliveryAddress) (*kapilka_response.DeliveryAddress, error) {
	if address == nil {
		return nil, fmt.Errorf("malumotlar yetarli emas")
	}
	if address.ID == 0 || address.Address == "" || address.Title == "" || address.Latitude == 0 || address.Longitude == 0 {
		return nil, fmt.Errorf("malumotlar yetarli emas")
	}
	save := &models.Addresses{
		ID: uint(address.ID),
		UserID: ID,
		Title: address.Title,
		Address: address.Address,
		Long: address.Longitude,
		Lat: address.Latitude,
	}
	if err := a.AddressAddUseCase.AddressAdd(save); err != nil {
		return nil, err
	}
	resp := &kapilka_response.DeliveryAddress{
		ID: save.ID,
		Title: address.Title,
		Address: save.Address,
	}
	return resp, nil
}