// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccConfigResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: providerConfig + `
					resource "datalineage_config" "test" {
						project = "484892851355"
						ingestion = {
							rules = [{
								integration_selector = { integration = "DATAPROC" }
								lineage_enablement = { enabled = true }
							}]
						}
					}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("datalineage_config.test", "project", "484892851355"),
					resource.TestCheckResourceAttr("datalineage_config.test", "name", "projects/484892851355/locations/global/config"),
					resource.TestCheckResourceAttr("datalineage_config.test", "ingestion.rules.0.integration_selector.integration", "DATAPROC"),
					resource.TestCheckResourceAttr("datalineage_config.test", "ingestion.rules.0.lineage_enablement.enabled", "true"),

					resource.TestCheckResourceAttrSet("datalineage_config.test", "etag"),
				),
			},
			// ImportState testing
			{
				ResourceName:                         "datalineage_config.test",
				ImportState:                          true,
				ImportStateId:                        "projects/484892851355/locations/global/config",
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "name",
			},
			// Update and Read testing
			{
				Config: providerConfig + `
					resource "datalineage_config" "test" {
						project = "484892851355"
					  	ingestion = {
							rules = [{
					  			integration_selector = { integration = "DATAPROC" }
					  			lineage_enablement = { enabled = false }
							}]
				  		}
					}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("datalineage_config.test", "project", "484892851355"),
					resource.TestCheckResourceAttr("datalineage_config.test", "name", "projects/484892851355/locations/global/config"),
					resource.TestCheckResourceAttr("datalineage_config.test", "ingestion.rules.0.integration_selector.integration", "DATAPROC"),
					resource.TestCheckResourceAttr("datalineage_config.test", "ingestion.rules.0.lineage_enablement.enabled", "false"),

					resource.TestCheckResourceAttrSet("datalineage_config.test", "etag"),
				),
			},
		},
	})
}
