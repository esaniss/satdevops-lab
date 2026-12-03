terraform {
  required_version = ">= 1.6"
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = ">= 6.0, < 8.0"
    }
  }
  # Remote state (create the bucket once by hand, with versioning on):
  # backend "gcs" {
  #   bucket = "<project>-tfstate"
  #   prefix = "satdevops-lab"
  # }
}

provider "google" {
  project = var.project_id
  region  = var.region
  default_labels = {
    env        = "lab"
    managed-by = "terraform"
    team       = "cloud-infra"
  }
}

data "google_project" "this" {}
