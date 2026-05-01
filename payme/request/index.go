package request

import (
	"bytes"
	"encoding/json"
	// "fmt"
	"io"
	paymeclient "kapilka/payme/client"
	"kapilka/payme/response"
	"net/http"
)

// Универсальная модель
type PaymeRequest[T any] struct {
	ID     int64  `json:"id"`
	Method string `json:"method"`
	Params T      `json:"params"`
}

// Card creation
type CardCreate struct {
	Card Card `json:"card"`
	Save bool `json:"save"`
}

type Card struct {
	Number string `json:"number"`
	Expire string `json:"expire"`
}

// Verify card
type VerifyCard struct {
	ID	  int64	 `json:"id"`
	Token string `json:"token"`
	Code  string `json:"code"`
}

// --- Request methods ---

func (req *CardCreate) Request(client *paymeclient.Client, ID int64, method string) (paymeclient.ResponseInterface, error) {
	httpReq, err := MakeRequest(client)
	if err != nil {
		return nil, err
	}
	r := req.Convert(ID, method)
	jsonData, err := Marshal(r)
	if err != nil {
		return nil, err
	}
	httpReq.Body = io.NopCloser(bytes.NewBuffer(jsonData))
	// Set Content-Length is optional; http.Client will handle chunked if needed
	resp, err := DoRequest(httpReq)
	if err != nil {
		return nil, err
	}
	result, err := response.Response(resp)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (req *VerifyCard) Request(client *paymeclient.Client, ID int64, method string) (paymeclient.ResponseInterface, error) {
	httpReq, err := MakeRequest(client)
	if err != nil {
		return nil, err
	}
	r := req.Convert(ID, method)
	jsonData, err := Marshal(r)
	if err != nil {
		return nil, err
	}
	httpReq.Body = io.NopCloser(bytes.NewBuffer(jsonData))
	resp, err := DoRequest(httpReq)
	if err != nil {
		return nil, err
	}
	result, err := response.Response(resp)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Build HTTP request with headers
func MakeRequest(c *paymeclient.Client) (*http.Request, error) {
	// create empty POST request — body will be set by caller
	req, err := http.NewRequest("POST", c.URL, nil)
	if err != nil {
		return nil, err
	}
	request := SetHeaders(req, c)
	return request, nil
}

func SetHeaders(req *http.Request, c *paymeclient.Client) *http.Request {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Auth", c.FirstKey)
	return req
}

// Converters
func (req *CardCreate) Convert(ID int64, method string) *PaymeRequest[CardCreate] {
	return &PaymeRequest[CardCreate]{
		ID:     ID,
		Method: method,
		Params: CardCreate{
			Card: Card{
				Number: req.Card.Number,
				Expire: req.Card.Expire,
			},
			Save: req.Save,
		},
	}
}

func (req *VerifyCard) Convert(ID int64, method string) *PaymeRequest[VerifyCard] {
	return &PaymeRequest[VerifyCard]{
		ID:     ID,
		Method: method,
		Params: VerifyCard{
			ID: ID,
			Token: req.Token,
			Code:  req.Code,
		},
	}
}

// Generic marshal
func Marshal[T any](r *PaymeRequest[T]) ([]byte, error) {
	data, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func DoRequest(request *http.Request) (*http.Response, error) {
	client := http.Client{}
	resp, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
