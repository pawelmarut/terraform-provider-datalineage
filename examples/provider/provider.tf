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