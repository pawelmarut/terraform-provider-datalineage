terraform {
  required_providers {
    datalineage = {
      source = "hashicorp.com/google/datalineage"
    }
  }
}

provider "datalineage" {
  host = "https://datalineage.googleapis.com/v1"
  token = "abc123"
}

data "datalineage_config" "project" {
  name = "projects/gcp-open-lineage-testing/locations/global/config"
}

output "project_config" {
  value = data.datalineage_config.project
}