package itemgroupget

import (
	ItemGroupUseCase "kapilka/kopilka/domain/interfaces"
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"
)

type ItemGroupsUseCase struct {
	ItemGroupsUseCase ItemGroupUseCase.ItemGroupGetRepositoryInterface
}

func NewItemGroupUseCase(item ItemGroupUseCase.ItemGroupGetRepositoryInterface) interfaces.ItemGroupGetUseCaseInterface {
	return &ItemGroupsUseCase{
		ItemGroupsUseCase: item,
	}
}

func (i *ItemGroupsUseCase) ItemGroupGet() ([]*kapilka_response.ItemGroups, int64, error) {
	items, err := i.ItemGroupsUseCase.ItemGroupGet()
	if err != nil {
		return nil, 0, err
	}
	total, err := i.ItemGroupsUseCase.Count()
	if err != nil {
		return nil, 0, err
	}
	var groups []*kapilka_response.ItemGroups
	for _, val := range items {
		groups = append(groups, &kapilka_response.ItemGroups{
			ID: val.ID,
			Name: val.Name,
			NameEN: val.Name,
			NameUZ: val.Name,
			NameRU: val.Name,
			Path: val.PathName,
		})
	}
	return groups, total, nil
}