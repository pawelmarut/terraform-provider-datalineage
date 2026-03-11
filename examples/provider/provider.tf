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