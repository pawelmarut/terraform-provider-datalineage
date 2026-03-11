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

data "datalineage_config" "project" {
  name = "projects/484892851355/locations/global/config"
}

output "project_config" {
  description = "Data lineage configuration for the project"
  value       = data.datalineage_config.project
}