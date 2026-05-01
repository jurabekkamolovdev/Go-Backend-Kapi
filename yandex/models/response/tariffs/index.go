package models

type TariffsResponse struct {
    AvailableTariffs []Tariff `json:"available_tariffs"`
}

type Tariff struct {
    Name                 string                 `json:"name"`
    Title                string                 `json:"title"`
    Text                 string                 `json:"text"`
    MinimalPrice         float64                `json:"minimal_price"`
    SupportedRequirements []SupportedRequirement `json:"supported_requirements"`
    DeliveryOptions      []DeliveryOption       `json:"delivery_options,omitempty"`
}

type SupportedRequirement struct {
    Name     string           `json:"name"`
    Title    string           `json:"title"`
    Text     string           `json:"text"`
    Type     string           `json:"type"`
    Required bool             `json:"required"`
    Options  []RequirementOption `json:"options"`
}

type RequirementOption struct {
    Title string `json:"title"`
    Text  string `json:"text"`
    Value string `json:"value"`
}

type DeliveryOption struct {
    Description string `json:"description"`
}
