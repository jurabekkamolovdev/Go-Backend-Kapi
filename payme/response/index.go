package response

import (
	"encoding/json"
	"fmt"
	"io"
	"kapilka/kopilka/store/models/response/kapilka_response"
	paymeclient "kapilka/payme/client"
	"net/http"
)

// Универсальный ответ обёртка (не используется напрямую в CheckType, но полезно)
type PaymeResponse[T any] struct {
	ID     uint `json:"id"`
	Result T    `json:"result"`
}

// SentCode (при регистрации карточки — отправлен код)
type SentCode struct {
	Sent  bool   `json:"sent"`
	Phone string `json:"phone"`
	Wait  int64  `json:"wait"`
}

// ResponseCard (после успешной верификации)
type ResponseCard struct {
	Card Card `json:"card"`
}

type Card struct {
	Number    string `json:"number"`
	Expire    string `json:"expire"`
	Token     string `json:"token"`
	Recurrent bool   `json:"recurrent"`
	Verify    bool   `json:"verify"`
}

// Ошибка от Payme
type PaymeError struct {
	ID    int64 `json:"id"`
	Error Error `json:"error"`
}

type Error struct {
	Message string `json:"message"`
	Code    int64  `json:"code"`
	Data    string `json:"data"`
}

// ResponseInterface implementations: они принимают указатель в n и заполняют его
func (r *SentCode) Response(n interface{}, phone *kapilka_response.PaymentMethodResponse) error {
	// просто маршал/анмаршал для копирования в нужный тип
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, n); err != nil {
		return err
	}
	phone.Phone = r.Phone
	return nil
}

func (r *ResponseCard) Response(n interface{}, phone *kapilka_response.PaymentMethodResponse) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, n)
}

func (r *PaymeError) Response(n interface{}, phone *kapilka_response.PaymentMethodResponse) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, n)
}

// Главная точка: принять http.Response и вернуть правильную реализацию ResponseInterface
func Response(r *http.Response) (paymeclient.ResponseInterface, error) {
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}

	// Сначала распарсить в map чтобы понять структуру
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}

	// Ошибка
	if _, ok := raw["error"]; ok {
		var errPayme PaymeError
		if err := json.Unmarshal(body, &errPayme); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("xatolik: %s", errPayme.Error.Message)
	}
	// Успешный ответ: есть "result"
	if resultRaw, ok := raw["result"]; ok {
		// resultRaw обычно - map[string]any
		if resultMap, ok := resultRaw.(map[string]any); ok {
			// если есть "sent" => SentCode
			if _, hasSent := resultMap["sent"]; hasSent {
				var wrapper struct {
					ID     uint     `json:"id"`
					Result SentCode `json:"result"`
				}
				if err := json.Unmarshal(body, &wrapper); err != nil {
					return nil, err
				}
				return &wrapper.Result, nil
			}
			// если есть "card" => ResponseCard
			if _, hasCard := resultMap["card"]; hasCard {
				var wrapper struct {
					ID     uint         `json:"id"`
					Result ResponseCard `json:"result"`
				}
				if err := json.Unmarshal(body, &wrapper); err != nil {
					return nil, err
				}
				return &wrapper.Result, nil
			}
			// другие варианты можно дописать сюда при необходимости
		}
	}
	// Если ничего не подошло — вернуть nil ответ без ошибки
	return nil, nil
}
