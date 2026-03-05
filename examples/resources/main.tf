terraform {
  required_providers {
    datalineage = {
      source = "hashicorp.com/google/datalineage"
    }
  }
}

provider "datalineage" {
}

resource "datalineage_config" "project" {
  name = "projects/gcp-open-lineage-testing/locations/global/config"
  ingestion = {
    rules = [{
      integration_selector = { integration = "DATAPROC" }
      lineage_enablement = { enabled = true }
    }]
  }
}

output "project_config" {
  value = datalineage_config.project
}