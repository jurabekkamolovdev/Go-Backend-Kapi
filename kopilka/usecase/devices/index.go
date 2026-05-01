package devices

import (
	"errors"
	DevicesRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/usecase/interfaces"

	"gorm.io/gorm"
)

type DevicesUseCase struct {
	DevicesUseCase DevicesRepository.DevicesRepositoryInterface
}

func NewDevicesUseCase(deviceRepository DevicesRepository.DevicesRepositoryInterface) interfaces.DevicesUseCaseIneterface {
	return &DevicesUseCase{
		DevicesUseCase: deviceRepository,
	}
}

func (d *DevicesUseCase) CreateDevice(device *kapilka_request.HomeRequest) error {
	req := &models.Devices{
		DeviceID: device.DeviceID,
		DeviceType: device.DeviceType,
		Lang: device.Lang,
	}
	_, err := d.DevicesUseCase.Check(&req.DeviceID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := d.DevicesUseCase.Create(req); err != nil {
			return err
		}
		return nil
	}else if err != nil {
		return err
	}
	return nil
}