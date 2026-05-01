package request

// Item Get endpoint
type ItemRequest struct {
	Offset	int		`json:"offset"`
	Limit 	int 	`json:"limit"`
}

// Item Group
type ItemGroup struct {
	Name 	string 	`json:"name"`
}

type GetItemRequest struct {
	IDs 	[]uint	`json:"ids"`
	Offset	int		`json:"offset"`
	Limit 	int 	`json:"limit"`
}

type RetailCurstAddRequest struct {
	GroupID			int		`json:"group_id"`
	CustomerID		int		`json:"cutomer_id"`
	BarcodeValue	string	`json:"barcode_value"`
	BarcodeTypeID	int		`json:"barcode_type_id"`		
}

type OrderCreate struct {
	Document		Document	`json:"document"`
	Operations		[]*Operations `json:"operations"`
}

type Document struct {
	Date			int64		`json:"date"`
	FromID			int64		`json:"from_id"`
	PriceTypeID		int64		`json:"price_type_id"`
	CustomerID		int64		`json:"customer_id"`
	Address			string		`json:"address"`
	Location		Location	`json:"location"`
}

type Location struct {
	Latitude		float64		`json:"latitude"`
	Longitude		float64		`json:"longitude"`
}

type Operations struct {
	ItemID			int64		`json:"item_id"`
	Quantity		int64		`json:"quantity"`
	Price			int64		`json:"price"`
}