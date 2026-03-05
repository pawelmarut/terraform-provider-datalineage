terraform {
  required_providers {
    datalineage = {
      source = "hashicorp.com/google/datalineage"
    }
  }
}

provider "datalineage" {
  host = "https://datalineage.googleapis.com"
}

resource "datalineage_config" "project" {
  name = "projects/my-project/locations/global/config"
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