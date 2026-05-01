package regos_api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"kapilka/kopilka/config/store"
	request "kapilka/kopilka/store/models/request/regos_request"
	"kapilka/kopilka/store/models/response/regos_response"
	"net/http"
	"runtime"
)

type RegosResponse struct {
	Ok		bool		`json:"ok"`
	Result	Result		`json:"result"`
}

type Result struct {
	NewID	int64		`json:"new_id"`
}

func CreateOrderInRegos(req *request.OrderCreate) (*RegosResponse, error) {
	s, _ := store.LoadConfig()
	conf := s.GetUrl()
	url := conf + "DocOrderDelivery/AddFull"
	resp, err := CreateOrder(url, req)
	if err != nil {
		_, file, line, _ := runtime.Caller(0)
		return nil, fmt.Errorf("\n%s:%d\nItemGetda xatolik: %v", file, line, err)
	}
	var response RegosResponse
	Unmarshaling(resp, &response)
	if !response.Ok {
		return nil, fmt.Errorf("malumotlar yaralmadi")
	}
	return &response, nil
}

func GetItemByID(id []uint) (*regos_response.Item, error) {
	data := request.GetItemRequest{
		IDs: id,
		Limit: len(id),
	}
	s, _ := store.LoadConfig()
	conf := s.GetUrl()
	url := conf + "Item/Get"
	resp, err := GetItemRequest(url, data)
	if err != nil {
		_, file, line, _ := runtime.Caller(0)
		return nil, fmt.Errorf("\n%s:%d\nItemGetda xatolik: %v", file, line, err)
	}
	var response regos_response.Item
	Unmarshaling(resp, &response)
	return &response, nil
}

func CreateOrder(url string, data *request.OrderCreate) ([]byte, error) {
	jsonBody, err := json.Marshal(data)
	if err != nil {
		_, file, line, _ := runtime.Caller(0)
		return nil, fmt.Errorf("\n%s:%d\nJSON marshal xatolik: %v", file, line, err)
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonBody))
	if err != nil {
		_, file, line, _ := runtime.Caller(0)
		return nil, fmt.Errorf("\n%s:%d\nRequest yaratishda xatolik: %v", file, line, err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		_, file, line, _ := runtime.Caller(0)
		return nil, fmt.Errorf("\n%s:%d\nHTTP so‘rovda xatolik: %v", file, line, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_, file, line, _ := runtime.Caller(0)
		return nil, fmt.Errorf("\n%s:%d\nServer xatosi: %s", file, line, resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		_, file, line, _ := runtime.Caller(0)
		return nil, fmt.Errorf("\n%s:%d\nBody o‘qishda xatolik: %v", file, line, err)
	}

	return body, nil
}

func GetItemRequest(url string, data request.GetItemRequest) ([]byte, error) {
	jsonBody, err := json.Marshal(data)
	if err != nil {
		_, file, line, _ := runtime.Caller(0)
		return nil, fmt.Errorf("\n%s:%d\nJSON marshal xatolik: %v", file, line, err)
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonBody))
	if err != nil {
		_, file, line, _ := runtime.Caller(0)
		return nil, fmt.Errorf("\n%s:%d\nRequest yaratishda xatolik: %v", file, line, err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		_, file, line, _ := runtime.Caller(0)
		return nil, fmt.Errorf("\n%s:%d\nHTTP so‘rovda xatolik: %v", file, line, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_, file, line, _ := runtime.Caller(0)
		return nil, fmt.Errorf("\n%s:%d\nServer xatosi: %s", file, line, resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		_, file, line, _ := runtime.Caller(0)
		return nil, fmt.Errorf("\n%s:%d\nBody o‘qishda xatolik: %v", file, line, err)
	}

	return body, nil
}

func ItemGet() (*regos_response.ItemGetResponse, error) {
	s, _ := store.LoadConfig()
	conf := s.GetUrl()
	url := conf + "Item/Get"
	resp, err := PostRequest(url)
	if err != nil {
		_, file, line, _ := runtime.Caller(0)
		return nil, fmt.Errorf("\n%s:%d\nItemGetda xatolik: %v", file, line, err)
	}
	var response regos_response.ItemGetResponse
	Unmarshaling(resp, &response)
	return &response, nil
}

func ItemGroupsGet() ([]regos_response.Group, error) {
	s, _ := store.LoadConfig()
	conf := s.GetUrl()
	url := conf + "ItemGroup/Get"
	resp, err := PostRequest(url)
	if err != nil {
		_, file, line, _ := runtime.Caller(0)
		return nil, fmt.Errorf("\n%s:%d\nItemGroupsGetda xatolik: %v", file, line, err)
	}

	type GroupResponse struct {
		Ok     bool                   `json:"ok"`
		Result []regos_response.Group `json:"result"`
	}

	var response GroupResponse
	Unmarshaling(resp, &response)

	if !response.Ok {
		return nil, fmt.Errorf("ItemGroupsGet: API returned ok=false")
	}
	return response.Result, nil
}

func PostRequest(url string) ([]byte, error) {
	data := []byte(`{}`)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
	if err != nil {
		_, file, line, _ := runtime.Caller(0)
		return nil, fmt.Errorf("\n%s:%d\nPostRequestda xatolik: %v", file, line, err)
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		_, file, line, _ := runtime.Caller(0)
		return nil, fmt.Errorf("\n%s:%d\nPostRequesttda xatolik: %v", file, line, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		_, file, line, _ := runtime.Caller(0)
		return nil, fmt.Errorf("\n%s:%d\nPostRequestda xatolik: %v", file, line, err)
	}
	return body, nil	
}

func Unmarshaling(body []byte, resp interface{}) error {
	if err := json.Unmarshal(body, resp); err != nil {
		_, file, line, _ := runtime.Caller(0)
		return fmt.Errorf("\n%s:%d\nUnamarshal qilishda xatolik: %v", file, line, err)
	}
	return nil
}