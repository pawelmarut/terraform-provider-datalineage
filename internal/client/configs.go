// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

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

func (c *Client) UpdateConfig(name string, config Config) (*Config, error) {
	rb, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("PATCH", fmt.Sprintf("%s/%s", c.HostURL, name), strings.NewReader(string(rb)))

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

func (c *Client) DeleteConfig(name string, etag string) error {
	config := Config{
		Name:      name,
		Ingestion: &Ingestion{},
		Etag:      etag,
	}
	rb, err := json.Marshal(config)

	if err != nil {
		return err
	}
	req, err := http.NewRequest("PATCH", fmt.Sprintf("%s/%s", c.HostURL, name), strings.NewReader(string(rb)))

	if err != nil {
		return err
	}
	_, err = c.doRequest(req)

	if err != nil {
		return err
	}
	return nil
}
