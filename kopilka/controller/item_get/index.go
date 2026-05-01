package itemget

import (
	"kapilka/kopilka/store/models/request/kapilka_request"
	"kapilka/kopilka/store/models/response/kapilka_response"
	ItemsUseCase "kapilka/kopilka/usecase/interfaces"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ItemGetController struct {
	ItemGetController ItemsUseCase.ItemGetUseCaseInterface
}

func NewItemGetController(ItemUseCase ItemsUseCase.ItemGetUseCaseInterface) *ItemGetController {
	return &ItemGetController{
		ItemGetController: ItemUseCase,
	}
}

func (i *ItemGetController) GetItems(context *gin.Context) {
	var req kapilka_request.ItemGetRequest
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	
	var (
		resp  []*kapilka_response.Items
		total int64
		err   error
	)

	if req.ID > 0 {
		resp, total, err = i.ItemGetController.GetItemByID(req.ID)
	}else if req.Search != "" {
		resp, total, err = i.ItemGetController.GetItemByName(req.Search)
	}else if req.GroupID > 0 {
		resp, total, err = i.ItemGetController.GetItemByGroupID(req.GroupID)
	}else {
		resp, total, err = i.ItemGetController.GetItem(&req)
	}

	if err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}

	next_offset := int64(req.Offset + req.Limit)
	if next_offset >= total {
		next_offset = 0
	}
	context.JSON(http.StatusOK, kapilka_response.Paginations{
		Ok: true,
		Result: resp,
		NextOffset: next_offset,
		Total: total,
	})
}