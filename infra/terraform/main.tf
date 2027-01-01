# The Google Cloud side of mini-assure. The app itself is installed with Helm.

terraform {
  required_version = ">= 1.10"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 8.12"
    }
  }

  # Keep the state in the bucket that bootstrap/ created. Variables are not
  # allowed here, so we pass the bucket name to "terraform init" instead.
  backend "gcs" {
    prefix = "mini-assure"
  }
}

provider "google" {
  project = var.project_id
  region  = var.region
}
