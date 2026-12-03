resource "google_project_service" "apis" {
  for_each = toset([
    "compute.googleapis.com",
    "container.googleapis.com",
    "artifactregistry.googleapis.com",
    "iam.googleapis.com",
    "iamcredentials.googleapis.com",
    "sts.googleapis.com",
    "billingbudgets.googleapis.com",
  ])
  service            = each.value
  disable_on_destroy = false
}

resource "google_compute_network" "vpc" {
  name                    = "satdevops-vpc"
  auto_create_subnetworks = false
  routing_mode            = "REGIONAL"
  depends_on              = [google_project_service.apis]
}

# VPC-native GKE: pods and services get alias IP ranges from secondary ranges.
resource "google_compute_subnetwork" "gke" {
  name                     = "gke-${var.region}"
  region                   = var.region
  network                  = google_compute_network.vpc.id
  ip_cidr_range            = "10.0.0.0/20"
  private_ip_google_access = true

  secondary_ip_range {
    range_name    = "pods"
    ip_cidr_range = "10.4.0.0/14"
  }
  secondary_ip_range {
    range_name    = "services"
    ip_cidr_range = "10.8.0.0/20"
  }

  log_config { # VPC flow logs, sampled to keep costs down
    aggregation_interval = "INTERVAL_5_MIN"
    flow_sampling        = 0.1
  }
}

# Private nodes have no public IP: Cloud NAT gives them egress (image pulls, Helm repos).
resource "google_compute_router" "router" {
  name    = "satdevops-router"
  region  = var.region
  network = google_compute_network.vpc.id
}

resource "google_compute_router_nat" "nat" {
  name                               = "satdevops-nat"
  router                             = google_compute_router.router.name
  region                             = var.region
  nat_ip_allocate_option             = "AUTO_ONLY"
  source_subnetwork_ip_ranges_to_nat = "ALL_SUBNETWORKS_ALL_IP_RANGES"
  log_config {
    enable = true
    filter = "ERRORS_ONLY"
  }
}

# Simulated on-prem ground station network for the hybrid exercise (HA VPN target).
# Exercise 08 stretch goal: add google_compute_ha_vpn_gateway + BGP towards it.
resource "google_compute_subnetwork" "ground_station" {
  name          = "ground-station-${var.region}"
  region        = var.region
  network       = google_compute_network.vpc.id
  ip_cidr_range = "10.100.0.0/24"
}
