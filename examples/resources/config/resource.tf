terraform {
  required_providers {
    datalineage = {
      source = "hashicorp.com/google/datalineage"
    }
  }
}

provider "datalineage" {
  host  = "https://datalineage.googleapis.com/v1"
  token = "xyz"
}

resource "datalineage_config" "project" {
  name = "projects/484892851355/locations/global/config"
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