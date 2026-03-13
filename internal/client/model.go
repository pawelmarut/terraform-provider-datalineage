// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package client

type Config struct {
	Name      string     `json:"name,omitempty"`
	Ingestion *Ingestion `json:"ingestion,omitempty"`
	Etag      string     `json:"etag,omitempty"`
}

type Ingestion struct {
	Rules []*Rule `json:"rules,omitempty"`
}

type Rule struct {
	IntegrationSelector *IntegrationSelector `json:"integrationSelector,omitempty"`
	LineageEnablement   *LineageEnablement   `json:"lineageEnablement,omitempty"`
}

type IntegrationSelector struct {
	Integration string `json:"integration,omitempty"`
}

type LineageEnablement struct {
	Enabled bool `json:"enabled,omitempty"`
}
