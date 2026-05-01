package checkprice

import "time"


type CheckPriceRequest struct {
    Items          []Item        `json:"items"`
    RoutePoints    []RoutePoint  `json:"route_points"`
    Requirements   Requirements  `json:"requirements"`
    SkipDoorToDoor bool          `json:"skip_door_to_door"`
}

type Item struct {
    Size         Size    `json:"size"`
    Weight       float64 `json:"weight"`
    Quantity     int     `json:"quantity"`
    PickupPoint  int     `json:"pickup_point"`
    DropoffPoint int     `json:"dropoff_point"`
}

type Size struct {
    Length float64 `json:"length"`
    Width  float64 `json:"width"`
    Height float64 `json:"height"`
}

type RoutePoint struct {
    ID          int       `json:"id"`
    Coordinates []float64 `json:"coordinates"` // [longitude, latitude]
    Fullname    string    `json:"fullname"`
    Country     string    `json:"country"`
    City        string    `json:"city"`
    Street      string    `json:"street"`
    Building    string    `json:"building"`
    Porch       string    `json:"porch"`
    SFloor      string    `json:"sfloor"`
    SFlat       string    `json:"sflat"`
}

type Requirements struct {
    TaxiClass    string        `json:"taxi_class"`
    CargoType    string        `json:"cargo_type;omitempty"`
    CargoLoaders int           `json:"cargo_loaders"`
    ProCourier   bool          `json:"pro_courier"`
    CargoOptions []string      `json:"cargo_options;omitempty"`
    SameDayData  SameDayData   `json:"same_day_data"`
}

type SameDayData struct {
    DeliveryInterval DeliveryInterval `json:"delivery_interval"`
}

type DeliveryInterval struct {
    From time.Time `json:"from"`
    To   time.Time `json:"to"`
}
