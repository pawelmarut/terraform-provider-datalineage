variable "project_id" {
  type        = string
  description = "The ID of the project for which the data lineage configuration will be applied."
}

variable "access_token" {
  type        = string
  sensitive   = true
  description = "The access token used for authentication with datalineage config API calls."
}