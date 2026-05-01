package claimscancelinfo

// CancelInfoRequest — запрос для /integration/v2/claims/cancel-info  
// В документации указано, что claim_id передаётся как query‑параметр.  
type CancelInfoRequest struct {  
    ClaimID string `json:"-"` // передаётся в параметрах URL, а не в теле  
}

// CancelInfoResponse — ответ от API с информацией об отмене  
type CancelInfoResponse struct {  
    CancelState   CancelState `json:"cancel_state"`  
    Price         *string     `json:"price,omitempty"`          // цена отмены  
    PriceWithVAT  *string     `json:"price_with_vat,omitempty"`  // цена с НДС  
    Currency      *string     `json:"currency,omitempty"`        // валюта, например "RUB"  
}

// CancelState — возможные состояния отмены  
type CancelState string

const (  
    CancelStateFree        CancelState = "free"        // бесплатная отмена  
    CancelStatePaid        CancelState = "paid"        // платная отмена  
    CancelStateUnavailable CancelState = "unavailable" // отмена недоступна  
)

// APIError — модель ошибки API (пример, если нужен общий тип ошибок)  
type APIError struct {  
    Code    string `json:"code,omitempty"`  
    Message string `json:"message,omitempty"`  
}  
