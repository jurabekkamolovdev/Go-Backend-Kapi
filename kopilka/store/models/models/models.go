package models

import (
	"time"

	"github.com/google/uuid"
)



type User struct {
	ID        				uint     	`gorm:"primaryKey"`     // Первичный ключ с автоинкрементом
	Phone     				string   	`gorm:"column:phone;size:20;"`  	// Телефон, ограничим длину и сделаем уникальным
	FirstName 				string   	`gorm:"column:first_name;size:100"`   // Имя
	LastName  				string   	`gorm:"column:last_name;size:100"`    // Фамилия
	Lang      				string   	`gorm:"column:lang;size:10"`          // Язык (например, "uz", "ru", "en")
	CreatedAt 				time.Time	`gorm:"column:created_at;autoCreateTime"` // Дата создания
	Token					string		`gorm:"column:token"`
	CustomerID				int			`gorm:"column:cutomer_id"`
	CardID					int			`gorm:"column:card_id"`
}

type Orders struct {
	ID 						uint 		`gorm:"primaryKey"`
	UUID 					uuid.UUID 	`gorm:"column:uuid;type:uuid;default:uuid_generate_v4()"`
	UserID 					uint 		`gorm:"column:user_id"`
	DeliveryAmount 			int64 		`gorm:"column:delivery_amount"`
	Status 					string 		`gorm:"column:status"`
	Amount 					int 		`gorm:"column:amount"`
	CreatedAt 				time.Time 	`gorm:"column:created_at"`
}


type ItemGroups struct {
	ID          			uint  		`gorm:"primaryKey"`
	IMG						string		`gorm:"column:img"`
	Name        			string		`gorm:"column:name"`
	PathName    			string		`gorm:"column:path_name"`
	ParentID    			*uint 		`gorm:"column:parent_id"`
	ChildCount  			int   		`gorm:"column:child_count"`
}

type Items struct {
	ID               		uint    	`gorm:"primaryKey"`
	GroupID          		uint    	`gorm:"column:group_id"`
	SKU 			 		int	 		`gorm:"column:sku"`
	Articul          		string  	`gorm:"column:articul"`
	Price            		float64 	`gorm:"column:price"`
	DiscountPrice	 		int	 		`gorm:"column:discount_price"`
	DiscountPercent	 		int	 		`gorm:"column:discount_percent"`
	Name					string		`gorm:"column:name"`
	NameRu					string		`gorm:"column:name_ru"`
	NameUz					string		`gorm:"column:name_uz"`
	NameEn					string		`gorm:"column:name_en"`
	IMG				 		string	 	`gorm:"column:img"`
	Description      		string  	`gorm:"column:description"`
	Unit			 		string	 	`gorm:"column:unit"`
	UnitType		 		string	 	`gorm:"column:unit_type"`
	Stock            		float64 	`gorm:"column:stock"`
}

type DeliveryClaims struct {
	ID						uint		`gorm:"primaryKey"`
	UUID					uuid.UUID	`gorm:"column:uuid;type:uuid;default:uuid_generate_v4()"`
	UserID					uint		`gorm:"column:user_id"`
	OrderID					uint		`gorm:"column:order_id"`
	Status					string		`gorm:"column:status"`
	Amount					int			`gorm:"column:amount"`
	Long					int			`gorm:"column:long"`
	Lat						int			`gorm:"column:lat"`
	Address					string		`gorm:"column:address"`
}

type ComplementaryItems struct {
	ID						uint		`gorm:"primaryKey"`
	ItemID					uint		`gorm:"column:item_id"`
	ComplementaryItemID		uint		`gorm:"column:complementary_item_id"`
}

type Addresses struct {
	ID						uint		`gorm:"primaryKey"`
	UserID					uint		`gorm:"column:user_id"`
	Title					string		`gorm:"column:title"`
	Address					string		`gorm:"column:address"`
	Long					float64		`gorm:"column:long"`
	Lat						float64		`gorm:"column:lat"`
}

type Devices struct {
	ID						uint		`gorm:"primaryKey"`
	DeviceID				uuid.UUID	`gorm:"type:uuid;unique"`
	DeviceType				string		`gorm:"column:device_type"`
	Lang					string		`gorm:"lang"`
	CreatedAt				time.Time	`gorm:"column:created_at;autoCreateTime"`
}

type OrderOperations struct {
	ID						uint		`gorm:"primaryKey"`
	OrderID					uint		`gorm:"column:order_id"`
	ItemID					uint		`gorm:"column:item_id"`
	Quantity				float64		`gorm:"column:quantity"`
	Amount					uint		`gorm:"column:amount"`
	NewID					int64		`gorm:"column:new_id"`
}

type Carts struct {
	ID						uint		`gorm:"primaryKey"`
	DeviceID 				uuid.UUID 	`gorm:"column:device_id;type:uuid;unique"`
	Amount					int			`gorm:"column:amount;default:0"`
	CreatedAt				time.Time	`gorm:"column:created_at;autoCreateTime"`
}

type CartItems struct {
	ID						uint		`gorm:"primaryKey"`
	CartID					uint		`gorm:"column:cart_id"`
	ItemID					uint	 	`gorm:"column:item_id"`
	Quantity				float64		`gorm:"column:quantity"`
	Amount					int			`gorm:"column:amount"`
}

type Notifications struct {
	ID						uint		`gorm:"primaryKey"`
	UserID					uint		`gorm:"column:user_id"`
	Text					string		`gorm:"column:text"`
}

type OrderPayments struct {
	ID						uint		`gorm:"primaryKey"`
	UUID					uuid.UUID	`gorm:"type:uuid;default:uuid_generate_v4()"`
	OrderID					uint		`gorm:"column:order_id"`
	PaymentType				string		`gorm:"column:payment_type"`
	Amount					int			`gorm:"column:amount"`
	CreatedAt				time.Time	`gorm:"column:created_at"`				
}

type PaymentMethod struct {
	ID						uint		`gorm:"primaryKey"`
	UserID					uint		`gorm:"column:user_id"`
	CardNumber				string		`gorm:"column:card_number"`
	Expire					string		`gorm:"column:expire"`
	Token					string		`gorm:"column:token;unique"`
	Wait					int64		`gorm:"column:wait"`
	LastSent				time.Time	`gorm:"column:last_sent"`
	IsVerified				bool		`gorm:"column:is_verified"`
	CreatedAt				time.Time	`gorm:"column:created_at;autoCreateTime"`	
}

type RetailCards struct {
	ID						uint		`gorm:"primaryKey"`
	UserID					uint		`gorm:"column:user_id"`
	CardAmount				int			`gorm:"column:card_amount"`
	CardBarcode				int			`gorm:"column:card_barcode"`
}

type Attempt struct {
	ID						uint		`gorm:"primaryKey"`
	CreatedAt				time.Time	`gorm:"column:created_at;autoCreateTime"`
	RetryAfter				time.Time	`gorm:"column:retry_after"`
	Phone					string		`gorm:"column:phone"`
	CompleteTriesCount		int			`gorm:"column:complete_tries_count"`
	Code					int			`gorm:"column:code"`
}

type ChangePhoneAttempt struct {
	ID						uint		`gorm:"primaryKey"`
	CreatedAt				time.Time	`gorm:"column:created_at"`
	RetryAfter				time.Time	`gorm:"column:retry_after"`
	CompleteTriesCount		int			`gorm:"column:complete_tries_count"`
	Code					int			`gorm:"column:code"`
	UserID					uint		`gorm:"column:user_id"`
	NewPhone				string		`gorm:"column:new_phone"`
}

type Answers struct {
	Cart *Carts
	CartItems []*CartItems
	Items []*Items
	User *User
	Address *Addresses
}