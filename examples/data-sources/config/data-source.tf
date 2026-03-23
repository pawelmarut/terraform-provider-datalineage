terraform {
  required_providers {
    datalineage = {
      source = "registry.terraform.io/LegendPawel-Marut/datalineage"
    }
  }
}

provider "datalineage" {
  access_token = var.access_token
}

data "datalineage_config" "project" {
  project = var.project_id
}

output "project_config" {
  description = "Data lineage configuration for the project"
  value       = data.datalineage_config.project
}