package models

type OrderRequest struct {
    ClientRequirements ClientRequirements `json:"client_requirements"`
    Items              []Item             `json:"items"`
    RoutePoints        []RoutePoint       `json:"route_points"`
}

type ClientRequirements struct {
    TaxiClass string `json:"taxi_class"`
}

type Item struct {
    CostCurrency  string        `json:"cost_currency"`
    CostValue     string        `json:"cost_value"`
    PickupPoint   int           `json:"pickup_point"`
    DropoffPoint  int           `json:"dropoff_point"`
    Quantity      int64         `json:"quantity"`
    Title         string        `json:"title"`
    Fiscalization Fiscalization `json:"fiscalization"`
}

type Fiscalization struct {
    Article     string `json:"article"`
    ItemType    string `json:"item_type"`
    SupplierINN string `json:"supplier_inn"`
}

type RoutePoint struct {
    Address            Address           `json:"address"`
    Contact            Contact           `json:"contact"`
    PointID            int               `json:"point_id"`
    Type               string            `json:"type"`
    VisitOrder         int               `json:"visit_order"`
    PaymentOnDelivery  *PaymentMethodInfo `json:"payment_on_delivery"`
    Buyout             *PaymentMethodInfo `json:"buyout,omitempty"`
    SkipConfirmation   bool              `json:"skip_confirmation"`
    ExternalOrderID    string            `json:"external_order_id"`
}

type Address struct {
    Fullname    string    `json:"fullname"`
    Coordinates []float64 `json:"coordinates"`
}

type Contact struct {
    Name  string `json:"name"`
    Phone string `json:"phone"`
    Email string `json:"email,omitempty"`
}

type PaymentMethodInfo struct {
    PaymentMethod string `json:"payment_method"`
}
