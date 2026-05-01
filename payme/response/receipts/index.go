package receiptsresponse


type ReceiptResponse struct {
    JSONRPC string `json:"jsonrpc"`
    ID      string `json:"id"`
    Result  struct {
        Receipt Receipt `json:"receipt"`
    } `json:"result"`
}

type Receipt struct {
    ID          string       `json:"_id"`
    CreateTime  int64        `json:"create_time"`
    PayTime     int64        `json:"pay_time"`
    CancelTime  int64        `json:"cancel_time"`
    State       int          `json:"state"`
    Type        int          `json:"type"`
    External    bool         `json:"external"`
    Operation   int          `json:"operation"`
    Category    Category     `json:"category"`
    Error       interface{}  `json:"error"` // может быть null или объект
    Description string       `json:"description"`
    Detail      ReceiptDetail `json:"detail"`
    Amount      int          `json:"amount"`
    Currency    int          `json:"currency"`
    Commission  int          `json:"commission"`
    Account     []AccountField `json:"account"`
    Card        interface{}  `json:"card"`         // null
    Creator     interface{}  `json:"creator"`      // null
    Payer       interface{}  `json:"payer"`        // null
    SenderCard  interface{}  `json:"sender_card"`  // null
    Merchant    Merchant     `json:"merchant"`
    Meta        Meta         `json:"meta"`
    ProcessingID interface{} `json:"processing_id"` // null
}

type Category struct {
    ID        string `json:"_id"`
    Title     string `json:"title"`
    Color     string `json:"color"`
    Sort      int    `json:"sort"`
    Operation int    `json:"operation"`
    Indoor    bool   `json:"indoor"`
    MCC       struct {
        Visa []string `json:"visa"`
    } `json:"mcc"`
    Icon string `json:"icon"`
}

type ReceiptDetail struct {
    Discount    interface{} `json:"discount"`
    Shipping    interface{} `json:"shipping"`
    ReceiptType int         `json:"receipt_type"`
    Items       []ReceiptItem `json:"items"`
}

type ReceiptItem struct {
    Title       string `json:"title"`
    Price       int    `json:"price"`
    Count       int    `json:"count"`
    Code        string `json:"code"`
    Units       int    `json:"units"`
    VatPercent  int    `json:"vat_percent"`
    PackageCode int    `json:"package_code"`
}

type AccountField struct {
    Name  string `json:"name"`
    Title string `json:"title"`
    Value string `json:"value"`
    Main  bool   `json:"main,omitempty"`
}

type Merchant struct {
    ID           string      `json:"_id"`
    Name         string      `json:"name"`
    Organization string      `json:"organization"`
    Address      string      `json:"address"`
    BusinessID   string      `json:"business_id"`
    Epos         Epos        `json:"epos"`
    Restrictions interface{} `json:"restrictions"`
    Date         int64       `json:"date"`
    Logo         string      `json:"logo"`
    Type         string      `json:"type"`
    Terms        interface{} `json:"terms"`
}

type Epos struct {
    MerchantID string `json:"merchantId"`
    TerminalID string `json:"terminalId"`
}

type Meta struct {
    Source string `json:"source"`
    Owner  string `json:"owner"`
    Host   string `json:"host"`
}

