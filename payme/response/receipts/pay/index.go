package pay

type ReceiptResponse struct {
    JSONRPC string       `json:"jsonrpc"`
    ID      interface{}  `json:"id"` // null → interface{}
    Result  ReceiptResult `json:"result"`
}

type ReceiptResult struct {
    Receipt Receipt `json:"receipt"`
}

type Receipt struct {
    ID          string        `json:"_id"`
    CreateTime  int64         `json:"create_time"`
    PayTime     int64         `json:"pay_time"`
    CancelTime  int64         `json:"cancel_time"`
    State       int           `json:"state"`
    Type        int           `json:"type"`
    External    bool          `json:"external"`
    Operation   int           `json:"operation"`
    Category    interface{}   `json:"category"`   // null
    Error       interface{}   `json:"error"`      // null
    Description string        `json:"description"`
    Detail      interface{}   `json:"detail"`     // null
    Amount      int64         `json:"amount"`
    Commission  int64         `json:"commission"`
    Account     []AccountItem `json:"account"`
    Card        CardInfo      `json:"card"`
    Merchant    MerchantInfo  `json:"merchant"`
    Meta        interface{}   `json:"meta"`       // null
}

type AccountItem struct {
    Name  string `json:"name"`
    Title string `json:"title"`
    Value string `json:"value"`
}

type CardInfo struct {
    Number string `json:"number"`
    Expire string `json:"expire"`
}

type MerchantInfo struct {
    ID           string       `json:"_id"`
    Name         string       `json:"name"`
    Organization string       `json:"organization"`
    Address      string       `json:"address"`
    EPOS         EPOSInfo     `json:"epos"`
    Date         int64        `json:"date"`
    Logo         interface{}  `json:"logo"` // null
    Type         string       `json:"type"`
    Terms        interface{}  `json:"terms"` // null
    Payer        PayerInfo    `json:"payer"`
}

type EPOSInfo struct {
    MerchantID string `json:"merchantId"`
    TerminalID string `json:"terminalId"`
}

type PayerInfo struct {
    Phone string `json:"phone"`
}
