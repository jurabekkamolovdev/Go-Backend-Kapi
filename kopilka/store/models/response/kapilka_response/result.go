package kapilka_response

import (

	"github.com/google/uuid"
)


type KapilkaResponse struct {
	Ok		bool			`json:"ok"`
	Result	interface{}		`json:"result"`
}

type UserResponse struct {
	Ok		bool			`json:"ok"`
	Result	[]interface{}	`json:"result"`
	Token	string			`json:"token"`
}

type Pagination struct {
	Ok			bool				`json:"ok"`
	Result		[]interface{}		`json:"result"`
	NextOffset	int64				`json:"next_offset"`
	Total		int64				`json:"total"`
}

type Paginations struct {
	Ok			bool				`json:"ok"`
	Result		interface{}			`json:"result"`
	NextOffset	int64				`json:"next_offset"`
	Total		int64				`json:"total"`
}

type ItemGroupsResponse struct {
	Ok			bool				`json:"ok"`
	Result		interface{}			`json:"result"`
	Total		int64				`json:"total"`
}

type User struct {
	ID        				uint     	`json:"id"`
	Phone     				string   	`json:"phone"`
	FirstName 				string   	`json:"first_name"`
	LastName  				string   	`json:"last_name"`
	Lang      				string   	`json:"lang"`
	CreatedAt 				int64		`json:"created_at"`
	Token					string		`json:"token"`
}

type RUser struct {
	ID        				uint     	`json:"id"`
	Phone     				string   	`json:"phone"`
	FirstName 				string   	`json:"first_name"`
	LastName  				string   	`json:"last_name"`
	Lang      				string   	`json:"lang"`
	CreatedAt 				int64		`json:"created_at"`
}

type ItemGroups struct {
	ID 						uint 		`json:"id"`
	Name 					string 		`json:"name"`
	NameEN 					string 		`json:"name_en"`
	NameUZ 					string 		`json:"name_uz"`
	NameRU 					string 		`json:"name_ru"`
	Path 					string 		`json:"path"`
}

type Items struct {
	ID               		uint   		`json:"id"`
	GroupID          		uint   		`json:"group_id"`
	SKU						int			`json:"sku"`
	Articul          		string 		`json:"articul"`
	Price            		float64		`json:"price"`
	DiscountPrice			int			`json:"discount_price"`
	DiscountPercent			int			`json:"discount_percent"`
	Name					string		`json:"name"`
	NameRu					string		`json:"name_ru"`
	NameUz					string		`json:"name_uz"`
	NameEn					string		`json:"name_en"`
	IMG						string		`json:"img"`
	Unit					string		`json:"unit"`
	UnitType				string		`json:"unit_type"`
	Description      		string 		`json:"description"`
	Stock            		float64		`json:"stock"`
}

type Carts struct {
	ID						uint		`json:"id"`
	DeviceID				uuid.UUID	`json:"device_id"`
	Amount					int			`json:"amount"`
	CreatedAt				int64		`json:"created_at"`
}

type CartItems struct {
	ID						uint		`json:"id"`
	CartID					uint		`json:"cart_id"`
	Items					Items		`json:"items"`
	Quantity				float64		`json:"quantity"`
	Amount					int			`json:"amount"`
}

type Orders struct {
	ID					uint		`json:"id"`
	UserID				uint		`json:"user_id"`
	DeliveryAmount		int64		`json:"delivery_amount"`
	Status				string		`json:"status"`
	Amount				int			`json:"amount"`
	CreatedAt			int64		`json:"created_at"`
}

type OrderOperations struct {
	ID						uint		`json:"id"`
	OrderID					uint		`json:"order_id"`
	ItemID					uint		`json:"item_id"`
	Quantity				float64		`json:"quantity"`
	Amount					uint		`json:"amount"`
}

type PaymentMethod struct {
	ID						uint		`json:"id"`
	UserID					uint		`json:"user_id"`
	Number					string		`json:"number"`
	Expire					string		`json:"expire"`
	IsVerified				bool		`json:"is_verfied"`
}

type PaymentMethodResponse struct {
	Phone					string		`json:"phone"`
}

type DeliveryAddress struct {
	ID						uint		`json:"id"`
	Title					string		`json:"title"`
	Address					string		`json:"address"`
}