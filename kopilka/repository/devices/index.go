package devices

import (
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)


type DeviceRepository struct {
	db *gorm.DB
}

func NewDevicesRepository(db *gorm.DB) interfaces.DevicesRepositoryInterface {
	err := db.AutoMigrate(&models.Devices{})
	if err != nil {
		panic("deviceni migratsiyasida xatolik")
	}
	return &DeviceRepository{
		db: db,
	}
}

func (d *DeviceRepository) Create(device *models.Devices) error {
	return d.db.Create(device).Error
}

func (d *DeviceRepository) Check(deviceID *uuid.UUID) (*models.Devices, error) {
	var device models.Devices
	if err := d.db.Where("device_id = ?", deviceID).First(&device).Error; err != nil {
		return nil, err
	}
	return &device, nil
}