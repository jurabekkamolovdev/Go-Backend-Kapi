package addressedit

import (
	"fmt"
	AddressEditRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"
)

type AddressEditUseCase struct {
	AddressEditUseCase AddressEditRepository.AddressEditRepositoryInterface
}

func NewAddressEditUseCase(address AddressEditRepository.AddressEditRepositoryInterface) interfaces.AddressEditUseCaseInterface {
	return &AddressEditUseCase{
		AddressEditUseCase: address,
	}
}

func (a *AddressEditUseCase) AddressEdit(userID uint, req *kapilka_request.DeliveryAddressEdit) (*kapilka_response.DeliveryAddress, error) {

    if userID == 0 || req == nil {
        return nil, fmt.Errorf("malumotlar topilmadi")
    }

    if req.ID == 0 ||
        req.Edit.Title == "" ||
        req.Edit.Address == "" ||
        req.Edit.Latitude == 0 ||
        req.Edit.Longitude == 0 {
        return nil, fmt.Errorf("malumotlar topilmadi")
    }

    // Получаем все адреса пользователя
    addresses, err := a.AddressEditUseCase.GetAddressesByUserID(userID)
    if err != nil {
        return nil, err
    }

    // Ищем адрес по ID (НЕ по индексу!)
    var current *models.Addresses
    for _, v := range addresses {
        if v.ID == req.ID {
            current = v
            break
        }
    }

    if current == nil {
        return nil, fmt.Errorf("adress topilmadi")
    }

    // Обновляем данные
    current.Title = req.Edit.Title
    current.Address = req.Edit.Address
    current.Lat = req.Edit.Latitude
    current.Long = req.Edit.Longitude

    // Сохраняем
    updated, err := a.AddressEditUseCase.AddressEdit(current)
    if err != nil {
        return nil, err
    }

    // Формируем ответ
    return &kapilka_response.DeliveryAddress{
        ID:      updated.ID,
        Title:   updated.Title,
        Address: updated.Address,
    }, nil
}
