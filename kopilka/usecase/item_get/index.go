package itemget

import (
	"fmt"
	ItemGetRepository "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"
)

type ItemGetUseCase struct {
	ItemGetUseCase ItemGetRepository.ItemGetRepositoryInterface
}

func NewItemGetUseCase(itemGetRepository ItemGetRepository.ItemGetRepositoryInterface) interfaces.ItemGetUseCaseInterface {
	return &ItemGetUseCase{
		ItemGetUseCase: itemGetRepository,
	}
}

func (i *ItemGetUseCase) GetItemByID(ID uint) ([]*kapilka_response.Items, int64, error) {
	fmt.Println("data: ", ID)
	resp, err := i.ItemGetUseCase.GetItemByID(ID)
	if err != nil {
		return nil, 0, err
	}
	total, err := i.ItemGetUseCase.Count()
	if err != nil {
		return nil, 0, err
	}
	var Items []*kapilka_response.Items
	for _, val := range resp {
		fmt.Println(val.Price)
		Items = append(Items, &kapilka_response.Items{
			ID: val.ID,
			GroupID: val.GroupID,
			SKU: val.SKU,
			Articul: val.Articul,
			Price: val.Price,
			DiscountPrice: val.DiscountPrice,
			DiscountPercent: val.DiscountPercent,
			Name: val.Name,
			NameRu: val.NameRu,
			NameUz: val.NameUz,
			NameEn: val.NameEn,
			IMG: val.IMG,
			Description: val.Description,
			Unit: val.Unit,
			UnitType: val.UnitType,
			Stock: val.Stock,
		})
	}
	return Items, total, nil
}

func (i *ItemGetUseCase) GetItemByGroupID(GroupID uint) ([]*kapilka_response.Items, int64, error) {
	resp, err := i.ItemGetUseCase.GetItemByGroupID(GroupID)
	if err != nil {
		return nil, 0, err
	}
	total, err := i.ItemGetUseCase.Count()
	if err != nil {
		return nil, 0, err
	}
	var Items []*kapilka_response.Items
	for _, val := range resp {
		Items = append(Items, &kapilka_response.Items{
			ID: val.ID,
			GroupID: val.GroupID,
			SKU: val.SKU,
			Articul: val.Articul,
			Price: val.Price,
			DiscountPrice: val.DiscountPrice,
			DiscountPercent: val.DiscountPercent,
			Name: val.Name,
			NameRu: val.NameRu,
			NameUz: val.NameUz,
			NameEn: val.NameEn,
			IMG: val.IMG,
			Description: val.Description,
			Unit: val.Unit,
			UnitType: val.UnitType,
			Stock: val.Stock,
		})
	}
	return Items, total, nil
}

func (i *ItemGetUseCase) GetItemByName(name string) ([]*kapilka_response.Items, int64, error) {
	resp, err := i.ItemGetUseCase.GetItemByName(name)
	if err != nil {
		return nil, 0, err
	}
	total, err := i.ItemGetUseCase.Count()
	if err != nil {
		return nil, 0, err
	}
	var Items []*kapilka_response.Items
	for _, val := range resp {
		Items = append(Items, &kapilka_response.Items{
			ID: val.ID,
			GroupID: val.GroupID,
			SKU: val.SKU,
			Articul: val.Articul,
			Price: val.Price,
			DiscountPrice: val.DiscountPrice,
			DiscountPercent: val.DiscountPercent,
			Name: val.Name,
			NameRu: val.NameRu,
			NameUz: val.NameUz,
			NameEn: val.NameEn,
			IMG: val.IMG,
			Description: val.Description,
			Unit: val.Unit,
			UnitType: val.UnitType,
			Stock: val.Stock,
		})
	}
	return Items, total, nil
}

func (i *ItemGetUseCase) GetItem(req *kapilka_request.ItemGetRequest) ([]*kapilka_response.Items, int64, error) {
	resp, err := i.ItemGetUseCase.GetItems(req.Limit, req.Offset)
	if err != nil {
		return nil, 0, err
	}
	total, err := i.ItemGetUseCase.Count()
	if err != nil {
		return nil, 0, err
	}
	var Items []*kapilka_response.Items
	for _, val := range resp {
		Items = append(Items, &kapilka_response.Items{
			ID: val.ID,
			GroupID: val.GroupID,
			SKU: val.SKU,
			Articul: val.Articul,
			Price: val.Price,
			DiscountPrice: val.DiscountPrice,
			DiscountPercent: val.DiscountPercent,
			Name: val.Name,
			NameRu: val.NameRu,
			NameUz: val.NameUz,
			NameEn: val.NameEn,
			IMG: val.IMG,
			Description: val.Description,
			Unit: val.Unit,
			UnitType: val.UnitType,
			Stock: val.Stock,
		})
	}
	return Items, total, nil
}