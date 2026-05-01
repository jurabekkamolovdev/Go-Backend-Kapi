package regos_response

// Главный ответ от /api/v1/Item/Get
type ItemGetResponse struct {
	OK         bool   `json:"ok"`
	Result     []Item `json:"result"`
	NextOffset int    `json:"next_offset"`
	Total      int    `json:"total"`
}

// Описание товара (номенклатура)
type Item struct {
	ID              int        `json:"id"`
	Group           Group      `json:"group"`
	Department      Department `json:"department"`
	Vat             Vat        `json:"vat"`
	BarcodeList     string     `json:"barcode_list"`
	BaseBarcode     string     `json:"base_barcode"`
	Unit            Unit       `json:"unit"`
	Unit2           Unit       `json:"unit2"`
	Color           Color      `json:"color"`
	Size            Size       `json:"size"`
	Brand           Brand      `json:"brand"`
	Producer        Producer   `json:"producer"`
	Country         Country    `json:"country"`
	Compound        bool       `json:"compound"`
	DeletedMark     bool       `json:"deleted_mark"`
	ImageURL        string     `json:"image_url"`
	ParentID        int        `json:"parent_id"`
	HasChild        bool       `json:"has_child"`
	LastUpdate      int64      `json:"last_update"`
	Type            string     `json:"type"`
	Code            int        `json:"code"`
	Name            string     `json:"name"`
	Fullname        string     `json:"fullname"`
	Description     string     `json:"description"`
	Articul         string     `json:"articul"`
	Kdt             int        `json:"kdt"`
	MinQuantity     int        `json:"min_quantity"`
	Icps            string     `json:"icps"`
	Assemblable     bool       `json:"assemblable"`
	Disassemblable  bool       `json:"disassemblable"`
	IsLabeled       bool       `json:"is_labeled"`
	ComissionTin    string     `json:"comission_tin"`
	PackageCode     string     `json:"package_code"`
	Origin          string     `json:"origin"`
	PartnerID       int        `json:"partner_id"`
}

// Подструктуры:

type Group struct {
	ID         int    `json:"id"`
	ParentID   int    `json:"parent_id"`
	Name       string `json:"name"`
	Path       string `json:"path"`
	ChildCount int    `json:"child_count"`
	LastUpdate int64  `json:"last_update"`
}

type Department struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	LastUpdate int64  `json:"last_update"`
}

type Vat struct {
	ID         int     `json:"id"`
	Value      float64 `json:"value"`
	Name       string  `json:"name"`
	Enabled    bool    `json:"enabled"`
	LastUpdate int64   `json:"last_update"`
}

type Unit struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	KkmCode     int    `json:"kkm_code"`
	LastUpdate  int64  `json:"last_update"`
}

type Color struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	LastUpdate int64  `json:"last_update"`
}

type Size struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	LastUpdate int64  `json:"last_update"`
}

type Brand struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	LastUpdate int64  `json:"last_update"`
}

type Producer struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	LastUpdate int64  `json:"last_update"`
}

type Country struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Fullname   string `json:"fullname"`
	Code       string `json:"code"`
	Alfa2      string `json:"alfa2"`
	Alfa3      string `json:"alfa3"`
	LastUpdate int64  `json:"last_update"`
}
