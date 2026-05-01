package paymeclient

import (
	"kapilka/kopilka/config/store"
	"kapilka/kopilka/store/models/response/kapilka_response"
)

type Client struct {
	FirstKey  string
	SecondKey string
	URL       string
}

type RequestInterface interface {
	Request(client *Client, ID int64, method string) (ResponseInterface, error)
}

type ResponseInterface interface {
	// Fill provided value (pointer) with response content
	Response(res interface{}, phone *kapilka_response.PaymentMethodResponse) error
}

func (c *Client) Do(req RequestInterface, ID int64, method string) (ResponseInterface, error) {
	if err := c.Loading(); err != nil {
		return nil, err
	}
	resp, err := req.Request(c, ID, method)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *Client) Loading() error {
	conf, err := store.LoadConfig()
	if err != nil {
		return err
	}
	c.FirstKey = conf.GetPaymeID()
	c.SecondKey = conf.GetPaymeKey()
	c.URL = conf.GetPaymeAPI()
	return nil
}
