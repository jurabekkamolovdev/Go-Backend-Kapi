package delivery

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"kapilka/kopilka/store/models/models"
	acceptclaimsre "kapilka/yandex/models/request/accept_claims"
	checkprice "kapilka/yandex/models/request/check_price"
	c "kapilka/yandex/models/request/create_order"
	acceptclaimsres "kapilka/yandex/models/response/accept_claims"
	response "kapilka/yandex/models/response/check_price"
	ymodels "kapilka/yandex/models/response/check_price"
	yandexmodels "kapilka/yandex/models/response/create_order"
	tariffs "kapilka/yandex/models/response/tariffs"
	config "kapilka/yandex/yandex_config"
	"net/http"
	"strconv"
	"time"
	// "time"
)

type TariffRequest struct {
	StartPoint		[]float64		`json:"start_point"`
}

func DeliveryRequest(r *c.OrderRequest) error {
	cc, err := ClaimCreate(r)
	if err != nil {
		return err
	}
	if cc.Status == "delivered" || cc.Status == "cancelled" {
		return fmt.Errorf("status is bad")
	}
	time.Sleep(2 * time.Second)
	err = AcceptClaims(cc)
	if err != nil {
		return err
	}
	return nil
}

func DeliveryTariffRequest() (*tariffs.TariffsResponse, error) {
	conf := config.NewClient()

	requestData := &TariffRequest{
		StartPoint: []float64{39.788691, 64.443144},
	}
	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return nil, err
	}
	url := conf.URL + "tariffs"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+conf.Token)
	req.Header.Set("Accept-Language", "ru")
	resp, err := conf.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var response tariffs.TariffsResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func CheckPrice(cartItems []*models.CartItems, a *models.Addresses, i []*models.Items) (*ymodels.CheckPriceResponse, error) {
	reqdata := ConvertRequest(cartItems, a, i)
	jsonData, err := json.Marshal(reqdata)
	if err != nil {
		return nil, err
	}
	
	conf := config.NewClient()
	url := conf.URL + "check-price"
	request, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+conf.Token)
	request.Header.Set("Accept-Language", "ru")
	resp, err := conf.Client.Do(request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var checkprice response.CheckPriceResponse
	if err := json.Unmarshal(body, &checkprice); err != nil {
		return nil, err
	}
	return &checkprice, nil
}

func ConvertRequest(cartItems []*models.CartItems, a *models.Addresses, items []*models.Items) *checkprice.CheckPriceRequest {
	// Местное время Ташкента
	location, _ := time.LoadLocation("Asia/Tashkent")
	now := time.Now().In(location)
	
	conf := config.NewClient()
	
	// Создаём мапу для быстрого доступа
	itemsMap := make(map[uint]*models.Items)
	for _, item := range items {
		itemsMap[item.ID] = item
	}
	
	// Формируем Items с правильным количеством из корзины
	cpItems := make([]checkprice.Item, 0, len(cartItems))
	for _, cartItem := range cartItems {
		item := itemsMap[cartItem.ItemID]
		if item == nil {
			continue
		}
		
		cpItems = append(cpItems, checkprice.Item{
			Quantity:     int(cartItem.Quantity),

		})
	}
	return &checkprice.CheckPriceRequest{
		Items: cpItems,
		RoutePoints: []checkprice.RoutePoint{
			{
				ID:          1,
				Coordinates: []float64{conf.Long, conf.Lat},
				Fullname:    conf.Address,
			},
			{
				ID:          2,
				Coordinates: []float64{a.Long, a.Lat},
				Fullname:    a.Address,
			},
		},
		Requirements: checkprice.Requirements{
			TaxiClass:    "courier", // Попробуйте "courier"
			// CargoOptions: []string{"thermobag"},
			// CargoType:	  "lcv_m",
			SameDayData: checkprice.SameDayData{
				DeliveryInterval: checkprice.DeliveryInterval{
					From: now.Add(1 * time.Hour),
					To:   now.Add(4 * time.Hour),
				},
			},
		},
		SkipDoorToDoor: false,
	}
}

func ClaimCreate(r *c.OrderRequest) (*yandexmodels.CreateClaimResponse, error) {
	reqdata, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}
	fmt.Println("REQUEST: ", string(reqdata))
	requestID := time.Now().UnixMilli()
	conf := config.NewClient()
	url := conf.URL + "claims/create"
	request, err := http.NewRequest("POST", url, bytes.NewBuffer(reqdata))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+conf.Token)
	request.Header.Set("Accept-Language", "ru")
	q := request.URL.Query()
	q.Add("request_id", InttoS(requestID))
	request.URL.RawQuery = q.Encode()
	resp, err := conf.Client.Do(request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	fmt.Println("CREATE: ", string(body))
	if err != nil {
		return nil, err
	}
	var response yandexmodels.CreateClaimResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func AcceptClaims(c *yandexmodels.CreateClaimResponse) error {
	if c.ID == "" {
		return fmt.Errorf("claim_id is empty")
	}
	rdata := acceptclaimsre.ClaimsAcceptRequest{
		Version: int64(c.Version),
	}
	jdata, err := json.Marshal(rdata)
	if err != nil {
		return err
	}
	conf := config.NewClient()
	url := conf.URL + "claims/accept"
	request, err := http.NewRequest("POST", url, bytes.NewBuffer(jdata))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+conf.Token)
	request.Header.Set("Accept-Language", "ru")
	q := request.URL.Query()
	q.Add("claim_id", c.ID)
	request.URL.RawQuery = q.Encode()
	resp, err := conf.Client.Do(request)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	var r acceptclaimsres.CreateClaimResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return err
	}
	return nil
}

func InttoS(i int64) string {
	str := strconv.FormatInt(i, 10)
	return str
} 