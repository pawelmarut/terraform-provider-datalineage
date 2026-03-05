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

data "datalineage_config" "project" {
  name = "projects/my-project/locations/global/config"
}

output "project_config" {
  value = data.datalineage_config.project
}