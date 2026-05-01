package itemgroupget

import (
	"kapilka/kopilka/store/models/response/kapilka_response"
	"kapilka/kopilka/usecase/interfaces"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ItemGroupGetController struct {
	ItemGroupGetController interfaces.ItemGroupGetUseCaseInterface
}

func NewItemGroupGetController(item interfaces.ItemGroupGetUseCaseInterface) *ItemGroupGetController {
	return &ItemGroupGetController{
		ItemGroupGetController: item,
	}
}

func (i *ItemGroupGetController) ItemGroupGet(context *gin.Context) {
	groups, total, err := i.ItemGroupGetController.ItemGroupGet()
	if err != nil {
		context.JSON(http.StatusOK, kapilka_response.KapilkaResponse{
			Ok: false,
			Result: []interface{}{},
		})
		return
	}
	context.JSON(http.StatusOK, kapilka_response.ItemGroupsResponse{
		Ok: true,
		Result: groups,
		Total: total,
	})
}