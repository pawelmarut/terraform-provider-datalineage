package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func (c *Client) GetConfig(name string) (*Config, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/%s", c.HostURL, name), nil)
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	config := Config{}
	err = json.Unmarshal(body, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

func (c *Client) CreateConfig(config Config) (*Config, error) {
	rb, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("PATCH", fmt.Sprintf("%s/%s", c.HostURL, config.Name), strings.NewReader(string(rb)))
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	result := Config{}
	err = json.Unmarshal(body, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateOrder - Updates an order
//func (c *Client) UpdateOrder(orderID string, orderItems []OrderItem) (*Order, error) {
//	rb, err := json.Marshal(orderItems)
//	if err != nil {
//		return nil, err
//	}
//
//	req, err := http.NewRequest("PUT", fmt.Sprintf("%s/orders/%s", c.HostURL, orderID), strings.NewReader(string(rb)))
//	if err != nil {
//		return nil, err
//	}
//
//	body, err := c.doRequest(req)
//	if err != nil {
//		return nil, err
//	}
//
//	order := Order{}
//	err = json.Unmarshal(body, &order)
//	if err != nil {
//		return nil, err
//	}
//
//	return &order, nil
//}
//
//// DeleteOrder - Deletes an order
//func (c *Client) DeleteOrder(orderID string) error {
//	req, err := http.NewRequest("DELETE", fmt.Sprintf("%s/orders/%s", c.HostURL, orderID), nil)
//	if err != nil {
//		return err
//	}
//
//	body, err := c.doRequest(req)
//	if err != nil {
//		return err
//	}
//
//	if string(body) != "Deleted order" {
//		return errors.New(string(body))
//	}
//
//	return nil
//}
