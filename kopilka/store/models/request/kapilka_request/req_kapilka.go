package kapilka_request

import (
	"time"

	"github.com/google/uuid"
)

type HomeRequest struct {
	ID						uint		`json:"id"`
	DeviceID 				uuid.UUID 	`json:"device_id"`
	DeviceType 				string 		`json:"device_type"`
	Lang					string		`json:"lang"`
}

type ItemGetRequest struct {
	ID						uint		`json:"id"`
	GroupID					uint		`json:"group_id"`
	Search					string		`json:"search"`
	Offset 					int 		`json:"offset"`
	Limit					int			`json:"limit"`
}

type Attempt struct {
	ID						uint		`json:"id"`
	FirstName				string		`json:"first_name"`
	LastName				string		`json:"last_name"`
	Phone					string		`json:"phone"`
	Code					int			`json:"code"`
	Lang					string		`json:"lang"`
	CreatedAt				int64		`json:"created_at"`
}

type ChangePhoneAttempt struct {
	ID						uint		`json:"id"`
	NewPhone				string		`json:"new_phone"`
	Code					int			`json:"code"`
}

type CartItemAddRequest struct {
	ItemID					uint		`json:"item_id"`
	Quantity				float64		`json:"quantity"`
}

type OrderGetRequest struct {
	Offset					int			`json:"offset"`
	Limit					int			`json:"limit"`
}

type OrderOperationsRequest struct {
	OrderID 			uint			`json:"order_id"`
	Offset				int				`json:"offset"`
	Limit				int				`json:"limit"`
}

type WebHook struct {
	Action					string			`json:"action"`
	EventID					uuid.UUID		`json:"event_id"`
	OccuredAt				time.Time		`json:"occured_at"`
	ConnectedIntegrationID	string			`json:"connected_integration_id"`
	Data					Data1			`json:"data"`
}

type Data1 struct {
	Action					string			`json:"action"`
	Data					Data			`json:"data"`
}

type Data struct {
	ID						[]uint			`json:"id"`
}

type PaymentMethodRequest struct {
	CardNumber				string			`json:"card_number"`
	ExpireDay				int				`json:"expire_day"`
	ExpireMonth				int				`json:"expire_month"`
	Code					string			`json:"code"`
	Save					bool			`json:"save"`
}

type DeliveryMethod struct {
	ID          string  `json:"id"`
	Type        string  `json:"type"`          // express | standard | scheduled
	Title       string  `json:"title"`
	Description string  `json:"description"`
	ExtraCost   *float64 `json:"extraCost"`    // null или число
	IsAvailable bool    `json:"isAvailable"`
}

type DeliveryAddress struct {
    ID        int64   `json:"id"`
    Title     string  `json:"title"`     // "Дом", "Работа"
    Address   string  `json:"address"`   // Полный адрес
    Latitude  float64 `json:"latitude"`
    Longitude float64 `json:"longitude"`
}

type DeliveryAddressGet struct {
	Offset	int64	`json:"offset"`
	Limit	int64	`json:"limit"`
}

type DeliveryAddressEdit struct {
	ID			uint		`json:"id"`
	Edit		Edit		`json:"new_address"`
}

type Edit struct {
	Title		string		`json:"title"`
	Address		string		`json:"address"`
	Latitude	float64		`json:"latitude"`
	Longitude	float64		`json:"longitude"`
}

type OrderAddRequest struct {
	AddressID		int64		`json:"address_id"`
	PaymentMethodID	int64		`json:"payment_method_id"`
}