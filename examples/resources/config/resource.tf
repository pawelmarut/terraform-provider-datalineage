terraform {
  required_providers {
    datalineage = {
      source = "registry.terraform.io/LegendPawel-Marut/datalineage"
    }
  }
}

provider "datalineage" {
  access_token = "gcp_access_token"
}

resource "datalineage_config" "project" {
  project = "gcp_project_id"
  ingestion = {
    rules = [{
      integration_selector = { integration = "DATAPROC" }
      lineage_enablement   = { enabled = true }
    }]
  }
}

output "project_config" {
  description = "Data lineage configuration for the project"
  value       = datalineage_config.project
}