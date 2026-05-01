package response

import "time"

type CheckPriceResponse struct {
	Price          string         `json:"price"`
	CurrencyRules  CurrencyRules  `json:"currency_rules"`
	Requirements   Requirements   `json:"requirements"`
	DistanceMeters float64        `json:"distance_meters"`
	ETA            float64        `json:"eta"`
	ZoneID         string         `json:"zone_id"`
}

type CurrencyRules struct {
	Code     string `json:"code"`
	Text     string `json:"text"`
	Template string `json:"template"`
	Sign     string `json:"sign"`
}

type Requirements struct {
	SameDayData SameDayData `json:"same_day_data"`
}

type SameDayData struct {
	DeliveryInterval DeliveryInterval `json:"delivery_interval"`
}

type DeliveryInterval struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}