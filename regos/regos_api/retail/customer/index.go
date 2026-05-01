package customer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"kapilka/kopilka/config/store"
	"kapilka/kopilka/store/models/models"
)

// -------------------- STRUCTS --------------------

// ---- Запрос для batch ----

type BatchRequest struct {
	StopOnError bool        `json:"stop_on_error"`
	Requests    []BatchItem `json:"requests"`
}

type BatchItem struct {
	Key     string      `json:"key"`
	Path    string      `json:"path"`
	Payload interface{} `json:"payload"`
}

// ---- Ответ batch ----

type BatchResponse struct {
	Ok     bool          `json:"ok"`
	Result []BatchResult `json:"result"`
}

type BatchResult struct {
	Key      string           `json:"key"`
	Status   int              `json:"status"`
	Response BatchSubResponse `json:"response"`
}

type BatchSubResponse struct {
	Ok     bool                `json:"ok"`
	Result BatchInnerResultRaw `json:"result"`
}

type BatchInnerResultRaw struct {
	NewID *int64 `json:"new_id,omitempty"`
	Value *int64 `json:"value,omitempty"` // ← число вместо строки
}

// ---- Проверка клиента ----

type CheckCustomerRequest struct {
	Search string `json:"search"`
}

type Response struct {
	Ok     bool               `json:"ok"`
	Result []ResponseCustomer `json:"result"`
}

type ResponseCustomer struct {
	ID		uint	`json:"id"`
	CreatedAt	int64	`json:"last_update"`
	MainPhone string `json:"main_phone"`
}

// ---- Модель для добавления клиента ----

type Request struct {
	GroupID   int    `json:"group_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	MainPhone string `json:"main_phone"`
}

// ---- Итоговый результат после batch ----

type BatchCustomerResult struct {
	CustomerID   int64  `json:"customer_id"`
	BarcodeValue int64	 `json:"barcode_value"`
	CardID       int64  `json:"card_id"`
}

// -------------------- MAIN FUNCTION --------------------

// SentBatch отправляет batch-запрос и возвращает результат
func SentBatch(user *models.User) (*BatchCustomerResult, error) {
	url := LoadUrl()

	// Создаём HTTP-запрос
	request, err := MakeRequest(url)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания запроса: %w", err)
	}

	// Формируем тело запроса
	data := Convert(user)
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("ошибка сериализации json: %w", err)
	}
	request.Body = io.NopCloser(bytes.NewBuffer(jsonData))

	// Выполняем запрос
	response, err := ClientDo(request)
	if err != nil {
		return nil, fmt.Errorf("ошибка выполнения запроса: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения тела ответа: %w", err)
	}

	// Разбираем JSON
	var batchResp BatchResponse
	if err := json.Unmarshal(body, &batchResp); err != nil {
		return nil, fmt.Errorf("ошибка парсинга JSON: %w", err)
	}
	if !batchResp.Ok {
		return nil, fmt.Errorf("batch-запрос вернул ошибку")
	}
	// Собираем результат
	var result BatchCustomerResult

	for _, item := range batchResp.Result {
		if !item.Response.Ok {
			return nil, fmt.Errorf("ошибка в подпункте %s (status %d)", item.Key, item.Status)
		}

		switch item.Key {
		case "RetailCustmerAdd":
			if item.Response.Result.NewID != nil {
				result.CustomerID = *item.Response.Result.NewID
			}

		case "BarcodeGenerateEan13":
			if item.Response.Result.Value != nil {
				result.BarcodeValue = *item.Response.Result.Value
			}

		case "RetailCardAdd":
			if item.Response.Result.NewID != nil {
				result.CardID = *item.Response.Result.NewID
			}
		}
	}

	return &result, nil
}

// -------------------- Check Customer --------------------

func CheckCustomer(num string) (*models.Attempt, error) {
	conf, err := store.LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("ошибка загрузки конфигурации: %w", err)
	}

	url := conf.GetUrl() + "RetailCustomer/Get"
	requestData := CheckCustomerRequest{Search: num}

	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return nil, fmt.Errorf("ошибка сериализации json: %w", err)
	}
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("ошибка создания запроса: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ошибка выполнения запроса: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения ответа: %w", err)
	}

	var customer Response
	if err := json.Unmarshal(body, &customer); err != nil {
		return nil, fmt.Errorf("ошибка парсинга JSON: %w", err)
	}
	// если Regos не вернул клиентов
	if !customer.Ok || len(customer.Result) == 0 {
		return nil, nil // просто возвращаем nil, без panic
	}
	attempt := &models.Attempt{
		ID: customer.Result[0].ID,
		CreatedAt: time.Unix(customer.Result[0].CreatedAt, 0),
		Phone: customer.Result[0].MainPhone,
	}
	return attempt, nil
}

// -------------------- Helpers --------------------

// Получение URL из конфига
func LoadUrl() string {
	conf, _ := store.LoadConfig()
	return conf.GetUrl() + "batch"
}

// Создание HTTP-запроса
func MakeRequest(url string) (*http.Request, error) {
	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return req, nil
}

// Преобразование пользователя в batch-запрос
func Convert(user *models.User) *BatchRequest {
	return &BatchRequest{
		StopOnError: false,
		Requests: []BatchItem{
			{
				Key:  "RetailCustmerAdd",
				Path: "RetailCustomer/Add",
				Payload: Request{
					GroupID:   1,
					FirstName: user.FirstName,
					LastName:  user.LastName,
					MainPhone: user.Phone,
				},
			},
			{
				Key:     "BarcodeGenerateEan13",
				Path:    "Barcode/GenerateEan13",
				Payload: map[string]interface{}{},
			},
			{
				Key:  "RetailCardAdd",
				Path: "RetailCard/Add",
				Payload: map[string]interface{}{
					"group_id":        1,
					"customer_id":     "${RetailCustmerAdd.result.new_id}",
					"barcode_value":   "${BarcodeGenerateEan13.result.value}",
					"barcode_type_id": 1,
				},
			},
		},
	}
}

// Отправка запроса
func ClientDo(request *http.Request) (*http.Response, error) {
	client := &http.Client{}
	return client.Do(request)
}

type RegosResponse struct {
	OK         bool         `json:"ok"`
	Result     []CardItem   `json:"result"`
	NextOffset int          `json:"next_offset"`
	Total      int          `json:"total"`
}

type CardItem struct {
	ID          int         `json:"id"`
	Group       Group       `json:"group"`
	Customer    Customer    `json:"customer"`
	BarcodeValue string     `json:"barcode_value"`
	BarcodeType BarcodeType `json:"barcode_type"`
	Promo       Promo       `json:"promo"`
	BonusAmount float64     `json:"bonus_amount"`
	Date        int64       `json:"date"`
	Unlimited   bool        `json:"unlimited"`
	ExpiryDate  string      `json:"expiry_date"`
	LastPurchase int64      `json:"last_purchase"`
	Enabled     bool        `json:"enabled"`
	LastUpdate  int64       `json:"last_update"`
}

type Group struct {
	ID         int    `json:"id"`
	ParentID   int    `json:"parent_id"`
	Name       string `json:"name"`
	ChildCount int    `json:"child_count"`
	LastUpdate int64  `json:"last_update"`
}

type Customer struct {
	ID           int         `json:"id"`
	Region       interface{} `json:"region"`
	Group        Group       `json:"group"`
	LastPurchase int64       `json:"last_purchase"`
	Debt         float64     `json:"debt"`
	Fields       interface{} `json:"fields"`
	DeletedMark  bool        `json:"deleted_mark"`
	LastUpdate   int64       `json:"last_update"`
	FirstName    string      `json:"first_name"`
	LastName     string      `json:"last_name"`
	MiddleName   interface{} `json:"middle_name"`
	FullName     string      `json:"full_name"`
	Sex          string      `json:"sex"`
	DateOfBirth  string      `json:"date_of_birth"`
	Address      interface{} `json:"address"`
	MainPhone    string      `json:"main_phone"`
	Phones       interface{} `json:"phones"`
	Email        interface{} `json:"email"`
	ReferID      int         `json:"refer_id"`
	Description  interface{} `json:"description"`
}

type BarcodeType struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	LastUpdate int64  `json:"last_update"`
}

type Promo struct {
	ID          int        `json:"id"`
	Name        string     `json:"name"`
	Type        PromoType  `json:"type"`
	Active      bool       `json:"active"`
	Days        []int      `json:"days"`
	StartTime   string     `json:"start_time"`
	EndTime     string     `json:"end_time"`
	StartDate   string     `json:"start_date"`
	EndDate     string     `json:"end_date"`
	Description interface{} `json:"description"`
	SubType     int        `json:"sub_type"`
	Priority    int        `json:"priority"`
	LastUpdate  int64      `json:"last_update"`
}

type PromoType struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	LastUpdate int64  `json:"last_update"`
}

func RetailCardGet(phone string) (*RegosResponse, error) {
	// Загружаем URL из конфига
	conf, err := store.LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("ошибка загрузки конфига: %w", err)
	}

	url := conf.GetUrl() + "RetailCard/Get"

	// Формируем тело запроса
	requestData := map[string]interface{}{
		"search": phone,
	}

	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return nil, fmt.Errorf("ошибка сериализации JSON: %w", err)
	}

	// Создаём HTTP-запрос
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("ошибка создания HTTP-запроса: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ошибка выполнения HTTP-запроса: %w", err)
	}
	defer resp.Body.Close()

	// Читаем ответ
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения ответа: %w", err)
	}

	// Парсим JSON
	var result RegosResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("ошибка парсинга JSON: %w", err)
	}

	// Проверка Regos
	if !result.OK {
		return nil, fmt.Errorf("ошибка: Regos вернул OK=false")
	}

	return &result, nil
}
