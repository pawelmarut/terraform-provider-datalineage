// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

const (
	providerConfig = `
		provider "datalineage" {
		  host     	= "https://datalineage.googleapis.com/v1"
		  token 	= "xyz"
		}
	`
)

var (
	testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
		"datalineage": providerserver.NewProtocol6WithError(New("test")()),
	}
)
