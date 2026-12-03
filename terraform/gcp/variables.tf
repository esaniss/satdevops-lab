variable "project_id" {
  type        = string
  description = "GCP project hosting the lab."
}

variable "region" {
  type    = string
  default = "europe-west9" # Paris
}

variable "zone" {
  type    = string
  default = "europe-west9-a" # zonal cluster = free control plane tier for one cluster
}

variable "authorized_cidr" {
  type        = string
  description = "Your public IP in CIDR form (curl -s ifconfig.me)/32 — allowed to reach the GKE API."
}

variable "github_repo" {
  type        = string
  description = "owner/repo allowed to push images through Workload Identity Federation."
}

variable "billing_account" {
  type        = string
  default     = ""
  description = "Billing account id for the budget alert. Empty = no budget created."
}

variable "monthly_budget_eur" {
  type    = number
  default = 30
}
