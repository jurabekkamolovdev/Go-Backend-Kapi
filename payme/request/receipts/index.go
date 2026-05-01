package paymereceipts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"kapilka/kopilka/store/models/models"
	paymeclient "kapilka/payme/client"
	receiptsresponse "kapilka/payme/response/receipts"
	"kapilka/payme/response/receipts/pay"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type ReceiptCreateRequest struct {
    ID      string                     `json:"id"`
    Method  string                     `json:"method"`
    Params  ReceiptCreateParams        `json:"params"`
}

type ReceiptCreateParams struct {
    Amount  int64                      `json:"amount"`
    Account ReceiptAccount             `json:"account"`
    Detail  ReceiptDetail              `json:"detail"`
}

type ReceiptAccount struct {
    PaymentUUID        string          `json:"payment_uuid"`
    PaymentDescription string          `json:"payment_description"`
    CustomerID         string          `json:"customer_id"`
}

type ReceiptDetail struct {
    ReceiptType int                    `json:"receipt_type"`
    Items       []ReceiptItem          `json:"items"`
}

type ReceiptItem struct {
    Title       string                 `json:"title"`
    Price       int64                  `json:"price"`
    Count       int                    `json:"count"`
    Code        string                 `json:"code"`
    Units       int                    `json:"units"`
    VatPercent  int                    `json:"vat_percent"`
    PackageCode int                    `json:"package_code"`
}

func ReceiptsPayme(r *models.Answers) (*receiptsresponse.ReceiptResponse, error) {
	rdata := Convert(r)
	jsondata, err := json.Marshal(rdata)
	if err != nil {
		return nil, err
	}
	var c paymeclient.Client
	if err := c.Loading(); err != nil {
		return nil, err
	}
	request, err := http.NewRequest("POST", c.URL, bytes.NewBuffer(jsondata))
	if err != nil {
		return nil, err
	}
	key := fmt.Sprintf("%s:%s", c.FirstKey, c.SecondKey)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Auth", key)
	client := http.Client{}
	resp, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var result receiptsresponse.ReceiptResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func Convert(r *models.Answers) *ReceiptCreateRequest {

    reqID := uuid.New().String()

    // Сумма чека — считаем из cart items
    var totalAmount int64 = 0
    for _, it := range r.CartItems {
        if it.Amount == 0 {
            it.Amount = 1000
        }
        totalAmount += int64(it.Quantity) * int64(it.Amount)
    }

    // Формируем массив items Payme
    paymeItems := make([]ReceiptItem, len(r.CartItems))
	for i, ci := range r.CartItems {
		var itemName, itemCode string
		if i < len(r.Items) && r.Items[i] != nil {
			itemName = r.Items[i].NameRu
			itemCode = r.Items[i].Articul
		}
		if itemName == "" {
			itemName = "tavar"
		}
		if ci.Amount == 0 {
			ci.Amount = 10
		}

		paymeItems[i] = ReceiptItem{
			Title:       itemName,
			Price:       int64(ci.Amount),
			Count:       int(ci.Quantity),
			Code:        itemCode,
			Units:       0,
			VatPercent:  0,
			PackageCode: 0,
		}
	}

    return &ReceiptCreateRequest{
        ID:     reqID,
        Method: "receipts.create",
        Params: ReceiptCreateParams{
            Amount: totalAmount,
            Account: ReceiptAccount{
                PaymentUUID:        fmt.Sprint(r.Cart.ID),
                PaymentDescription: "Оплата заказа в Kopilka",
                CustomerID:         fmt.Sprint(r.User.CustomerID),
            },
            Detail: ReceiptDetail{
                ReceiptType: 0,
                Items:       paymeItems,
            },
        },
    }
}

type ReceiptsPayRequest struct {
	ID 	int64	`json:"id"`
	Method string	`json:"method"`
	Params	Params	`json:"params"`
}

type Params struct {
	ID		string		`json:"id"`
	Token	string		`json:"token"`
}

func ReceiptsPay(id string, token string) error {
	i := time.Now().UnixMilli()
	rdata := payConverter(id, token, i)
	jsondata, err := json.Marshal(rdata)
	if err != nil {
		return err
	}
	var c paymeclient.Client
	if err := c.Loading(); err != nil {
		return err
	}
	request, err := http.NewRequest("POST", c.URL, bytes.NewBuffer(jsondata))
	if err != nil {
		return err
	}
	key := fmt.Sprintf("%s:%s", c.FirstKey, c.SecondKey)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Auth", key)
	client := http.Client{}
	resp, err := client.Do(request)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	var response pay.ReceiptResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return err
	}
	return nil
}

func payConverter(id, token string, i int64) *ReceiptsPayRequest {
	return &ReceiptsPayRequest{
		ID: i,
		Method: "receipts.pay",
		Params: Params{
			ID: id,
			Token: token,
		},
	}
}