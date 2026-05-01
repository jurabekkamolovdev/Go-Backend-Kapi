package webhook

import (
	"fmt"
	"kapilka/kopilka/config/store"
	"kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/models"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/regos_response"
	WebHookUseCaseInterface "kapilka/kopilka/usecase/interfaces"
	"kapilka/regos/regos_api"
)

type WebHookUseCase struct {
	WebHookRepository interfaces.WebHookRepositoryInterface
}

func NewWebHookUseCase(webhook interfaces.WebHookRepositoryInterface) WebHookUseCaseInterface.WebHookUseCaseInterface {
	return &WebHookUseCase{
		WebHookRepository: webhook,
	}
}

func (w *WebHookUseCase) WebHookUseCase(webhook *kapilka_request.WebHook) error {
	conf, _ := store.LoadConfig()
	if webhook.ConnectedIntegrationID != conf.TOKEN {
		return fmt.Errorf("ошибка с токеном")
	}
	itemID := webhook.Data.Data.ID
	if webhook.Data.Action == "ItemAdded" {
		SaveNewItem(itemID)
	}else if webhook.Data.Action == "ItemEdited" {
		EditItem(itemID)
	}else if webhook.Data.Action == "ItemDeleted" {
		DeleteItem(itemID)
	}else if webhook.Data.Action == "ItemDeleteMarked" {

	}
	return nil
}

func Contvert(newItem *regos_response.Item) *models.Items {
	return &models.Items{
		ID:              uint(newItem.ID),
		GroupID:         uint(newItem.Group.ID),     
		SKU:             newItem.Code,               
		Articul:         newItem.Articul,
		Price:           0,                     
		DiscountPrice:   0,
		DiscountPercent: 0,
		IMG:             newItem.ImageURL,
		Description:     newItem.Description,
		Unit:            newItem.Unit.Name,          	
		UnitType:        newItem.Unit.Type,   			
		Stock:           float64(newItem.MinQuantity), 
	}
}

func SaveNewItem(itemID []uint) {
	item, err := regos_api.GetItemByID(itemID)
	if err != nil {
		return
	}
	w := WebHookUseCase{}
	res := Contvert(item)
	if err := w.WebHookRepository.SaveItem(res); err != nil {
		return
	}
}

func EditItem(itemID []uint) {
	newItem, err := regos_api.GetItemByID(itemID)
	if err != nil {
		return
	}
	w := WebHookUseCase{}
	oldItem, err := w.WebHookRepository.GetItemByID(itemID)
	if err != nil {
		return
	}
	item := Contvert(newItem)
	oldItem.ID = uint(newItem.ID)
	if err := w.WebHookRepository.SaveItem(item); err != nil {
		return
	}
}

func DeleteItem(itemID []uint) {
	w := WebHookUseCase{}
	if err := w.WebHookRepository.DeleteItem(itemID); err != nil {
		return
	}
}