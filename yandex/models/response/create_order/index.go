package yandexmodels

type CreateClaimResponse struct {
	ID                    string               `json:"id"`
	CorpClientID          string               `json:"corp_client_id"`
	Items                 []Item               `json:"items"`
	RoutePoints           []RoutePointResponse `json:"route_points"`
	CurrentPointID        int64                `json:"current_point_id"`
	Status                string               `json:"status"`
	Version               int                  `json:"version"`
	UserRequestRevision   string               `json:"user_request_revision"`
	ErrorMessages         []ErrorMessage       `json:"error_messages"`
	EmergencyContact      Contact              `json:"emergency_contact"`
	SkipDoorToDoor        bool                 `json:"skip_door_to_door"`
	SkipClientNotify      bool                 `json:"skip_client_notify"`
	SkipEmergencyNotify   bool                 `json:"skip_emergency_notify"`
	SkipAct               bool                 `json:"skip_act"`
	OptionalReturn        bool                 `json:"optional_return"`
	ETA                   int                  `json:"eta"`
	CreatedTS             string               `json:"created_ts"`
	UpdatedTS             string               `json:"updated_ts"`
	LastStatusChangeTS    string               `json:"last_status_change_ts"`
	Pricing               Pricing              `json:"pricing"`
	ClientRequirements    ClientRequirements   `json:"client_requirements"`
	MatchedCars           []MatchedCar         `json:"matched_cars"`
	Warnings              []Warning            `json:"warnings"`
	PerformerInfo         PerformerInfo        `json:"performer_info"`
	CallbackProperties    CallbackProperties   `json:"callback_properties"`
	Due                   string               `json:"due"`
	ShippingDocument      string               `json:"shipping_document"`
	Comment               string               `json:"comment"`
	Revision              int                  `json:"revision"`
	RouteID               string               `json:"route_id"`
	SameDayData           SameDayData          `json:"same_day_data"`
}

// --------------------------------------------
// ERRORS
// --------------------------------------------
type ErrorMessage struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// --------------------------------------------
// ITEMS (совпадают с request)
// --------------------------------------------
type Item struct {
	ExtraID       string        `json:"extra_id"`
	PickupPoint   int           `json:"pickup_point"`
	DropoffPoint  int           `json:"dropoff_point"`
	DroppofPoint  int           `json:"droppof_point"`
	Title         string        `json:"title"`
	Size          Size          `json:"size"`
	Weight        float64       `json:"weight"`
	CostValue     string        `json:"cost_value"`
	CostCurrency  string        `json:"cost_currency"`
	Quantity      int           `json:"quantity"`
	Fiscalization Fiscalization `json:"fiscalization"`
	AgeRestricted bool          `json:"age_restricted"`
}

type Size struct {
	Length float64 `json:"length"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type Fiscalization struct {
	Excise      string     `json:"excise"`
	VatCodeStr  string     `json:"vat_code_str"`
	SupplierINN string     `json:"supplier_inn"`
	Article     string     `json:"article"`
	Mark        MarkCode   `json:"mark"`
	ItemType    string     `json:"item_type"`
}

type MarkCode struct {
	Kind string `json:"kind"`
	Code string `json:"code"`
}

// --------------------------------------------
// ROUTE POINT RESPONSE
// --------------------------------------------
type RoutePointResponse struct {
	ID                      int64                `json:"id"`
	Contact                 Contact              `json:"contact"`
	Address                 Address              `json:"address"`
	Type                    string               `json:"type"`
	VisitOrder              int                  `json:"visit_order"`
	VisitStatus             string               `json:"visit_status"`
	SkipConfirmation        bool                 `json:"skip_confirmation"`
	LeaveUnderDoor          bool                 `json:"leave_under_door"`
	MeetOutside             bool                 `json:"meet_outside"`
	NoDoorCall              bool                 `json:"no_door_call"`
	PaymentOnDelivery       PaymentOnDeliveryRes `json:"payment_on_delivery"`
	ExternalOrderID         string               `json:"external_order_id"`
	ExternalOrderCost       Cost                 `json:"external_order_cost"`
	ExpectedVisitInterval   VisitInterval        `json:"expected_visit_interval"`
	PickupCode              string               `json:"pickup_code"`
	ReturnReasons           []string             `json:"return_reasons"`
	ReturnComment           string               `json:"return_comment"`
	VisitedAt               VisitTimestamps      `json:"visited_at"`
}

// --------------------------------------------
// CONTACT & ADDRESS
// --------------------------------------------
type Contact struct {
	Name                 string `json:"name"`
	Phone                string `json:"phone"`
	PhoneAdditionalCode  string `json:"phone_additional_code"`
	Email                string `json:"email"`
}

type Address struct {
	Fullname       string   `json:"fullname"`
	Shortname      string   `json:"shortname"`
	Coordinates    []float64 `json:"coordinates"`
	Country        string   `json:"country"`
	City           string   `json:"city"`
	BuildingName   string   `json:"building_name"`
	Street         string   `json:"street"`
	Building       string   `json:"building"`
	Porch          string   `json:"porch"`
	SFloor         string   `json:"sfloor"`
	SFlat          string   `json:"sflat"`
	DoorCode       string   `json:"door_code"`
	DoorCodeExtra  string   `json:"door_code_extra"`
	DoorbellName   string   `json:"doorbell_name"`
	Comment        string   `json:"comment"`
	URI            string   `json:"uri"`
	Description    string   `json:"description"`
}

// --------------------------------------------
// PAYMENT ON DELIVERY
// --------------------------------------------
type PaymentOnDeliveryRes struct {
	PaymentRefID string             `json:"payment_ref_id"`
	ClientOrderID string            `json:"client_order_id"`
	IsPaid       bool               `json:"is_paid"`
	Cost         string             `json:"cost"`
	Customer     PaymentCustomer    `json:"customer"`
	PaymentMethod string            `json:"payment_method"`
	InvoiceLink  string             `json:"invoice_link"`
}

type PaymentCustomer struct {
	FullName string `json:"full_name"`
	INN      int64  `json:"inn"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
}

// --------------------------------------------
// PRICING
// --------------------------------------------
type Pricing struct {
	Offer             PricingOffer  `json:"offer"`
	Currency          string        `json:"currency"`
	CurrencyRules     CurrencyRules `json:"currency_rules"`
	FinalPricingCalcID string       `json:"final_pricing_calc_id"`
	FinalPrice        string        `json:"final_price"`
}

type PricingOffer struct {
	OfferID      string `json:"offer_id"`
	Price        string `json:"price"`
	ValidUntil   string `json:"valid_until"`
	PriceWithVAT string `json:"price_with_vat"`
}

type CurrencyRules struct {
	Code     string `json:"code"`
	Text     string `json:"text"`
	Template string `json:"template"`
	Sign     string `json:"sign"`
}

// --------------------------------------------
// CLIENT REQUIREMENTS
// --------------------------------------------
type ClientRequirements struct {
	TaxiClass      string   `json:"taxi_class"`
	CargoType      string   `json:"cargo_type"`
	CargoLoaders   int      `json:"cargo_loaders"`
	CargoOptions   []string `json:"cargo_options"`
	ProCourier     bool     `json:"pro_courier"`
	RentalDuration int      `json:"rental_duration"`
}

// --------------------------------------------
// MATCHED CARS
// --------------------------------------------
type MatchedCar struct {
	TaxiClass        string `json:"taxi_class"`
	ClientTaxiClass  string `json:"client_taxi_class"`
	CargoType        string `json:"cargo_type"`
	CargoTypeInt     string `json:"cargo_type_int"`
	CargoLoaders     int    `json:"cargo_loaders"`
	DoorToDoor       bool   `json:"door_to_door"`
	ProCourier       bool   `json:"pro_courier"`
}

// --------------------------------------------
// WARNINGS
// --------------------------------------------
type Warning struct {
	Source  string `json:"source"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// --------------------------------------------
// PERFORMER INFO
// --------------------------------------------
type PerformerInfo struct {
	CourierName  string `json:"courier_name"`
	LegalName    string `json:"legal_name"`
	CarModel     string `json:"car_model"`
	CarNumber    string `json:"car_number"`
	CarColor     string `json:"car_color"`
	CarColorHex  string `json:"car_color_hex"`
	TransportType string `json:"transport_type"`
}

// --------------------------------------------
// CALLBACK
// --------------------------------------------
type CallbackProperties struct {
	CallbackURL string `json:"callback_url"`
}

// --------------------------------------------
// TIMES & INTERVALS
// --------------------------------------------
type VisitInterval struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type VisitTimestamps struct {
	Expected               string `json:"expected"`
	ExpectedWaitingTimeSec int    `json:"expected_waiting_time_sec"`
	Actual                 string `json:"actual"`
}

// --------------------------------------------
// COST
// --------------------------------------------
type Cost struct {
	Value        string `json:"value"`
	Currency     string `json:"currency"`
	CurrencySign string `json:"currency_sign"`
}

// --------------------------------------------
// SAME DAY
// --------------------------------------------
type SameDayData struct {
	DeliveryInterval VisitInterval `json:"delivery_interval"`
}
