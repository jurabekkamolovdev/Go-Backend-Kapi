package webhook

import (
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"

	"gorm.io/gorm"
)

type WebHookRepository struct {
	db *gorm.DB
}

func NewWebHookRepository(db *gorm.DB) interfaces.WebHookRepositoryInterface {
	return &WebHookRepository{
		db: db,
	}
}

func (w *WebHookRepository) GetItemByID(id []uint) (*models.Items, error) {
	var resp models.Items
	if err := w.db.Where("id = ?", id).First(&resp).Error; err != nil {
		return nil, err
	}
	return &resp, nil
}

func (w *WebHookRepository) SaveItem(item *models.Items) error {
	return w.db.Save(item).Error
}

func (w *WebHookRepository) DeleteItem(itemID []uint) error {
	for _, val := range itemID {
		if err := w.db.Delete(&models.Items{}, val).Error; err != nil {
			return err
		}
	}
	return nil
}