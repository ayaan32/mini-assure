# Creates one thing: the bucket where the main Terraform code keeps its state.
# It has its own folder, so destroying the cluster never deletes the state.

terraform {
  required_version = ">= 1.10"

  required_providers {
    google = {
      source = "hashicorp/google"
      # Any 8.x version from 8.12 on, but never 9.0, which may break things.
      version = "~> 8.12"
    }
  }
}

provider "google" {
  project = var.project_id
  region  = var.region
}

resource "google_storage_bucket" "state" {
  # Bucket names are shared by everyone on Google Cloud, so ours starts with
  # the project id to make it unique.
  name     = "${var.project_id}-tfstate"
  location = var.region

  # Access is set for the whole bucket, not file by file.
  uniform_bucket_level_access = true

  # Nobody can make it public by mistake. State can contain secrets.
  public_access_prevention = "enforced"

  versioning {
    enabled = true
  }
}

# Printed after apply. The main Terraform code will need this name.
output "state_bucket" {
  value = google_storage_bucket.state.name
}
