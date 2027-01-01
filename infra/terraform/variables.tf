variable "project_id" {
  description = "The Google Cloud project to create things in."
  type        = string
  # No default, so Terraform stops if it is missing.
}

variable "region" {
  description = "Where to create things."
  type        = string
  default     = "europe-west1"
}

variable "zone" {
  description = "The one zone the cluster runs in."
  type        = string
  default     = "europe-west1-b"
}
