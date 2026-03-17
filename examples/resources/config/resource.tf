terraform {
  required_providers {
    datalineage = {
      source = "hashicorp.com/google/datalineage"
    }
  }
}

provider "datalineage" {
  access_token = "xyz"
}

resource "datalineage_config" "project" {
  project = "484892851355"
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