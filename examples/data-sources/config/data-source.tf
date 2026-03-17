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

data "datalineage_config" "project" {
  project = "484892851355"
}

output "project_config" {
  description = "Data lineage configuration for the project"
  value       = data.datalineage_config.project
}