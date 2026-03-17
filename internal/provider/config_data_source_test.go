// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccConfigDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig + `
					resource "datalineage_config" "test" {
						project = "484892851355"
						ingestion = {
							rules = [{
								integration_selector = { integration = "DATAPROC" }
								lineage_enablement = { enabled = true }
							}]
						}
					}

					data "datalineage_config" "test" { 
						project = "484892851355"
						depends_on = [datalineage_config.test]
					}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.datalineage_config.test", "name", "projects/484892851355/locations/global/config"),
					resource.TestCheckResourceAttr("data.datalineage_config.test", "ingestion.rules.0.integration_selector.integration", "DATAPROC"),
					resource.TestCheckResourceAttr("data.datalineage_config.test", "ingestion.rules.0.lineage_enablement.enabled", "true"),

					resource.TestCheckResourceAttrSet("data.datalineage_config.test", "etag"),
				),
			},
		},
	})
}
