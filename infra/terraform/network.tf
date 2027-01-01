# A private network for the cluster.
resource "google_compute_network" "main" {
  name = "mini-assure"
  # Otherwise Google adds a subnet in every region. We want just our own.
  auto_create_subnetworks = false
}

# One subnet with three address ranges that must not overlap.
resource "google_compute_subnetwork" "gke" {
  name    = "gke"
  network = google_compute_network.main.id
  region  = var.region

  # For the machines (nodes): 256 addresses.
  ip_cidr_range = "10.10.0.0/24"

  # For the pods: 65,536 addresses. GKE gives each node a block of 256, so
  # this is enough for 256 nodes.
  secondary_ip_range {
    range_name    = "pods"
    ip_cidr_range = "10.20.0.0/16"
  }

  # TODO(Ayaan): add a second secondary range called "services", for the
  # Services. It needs 4,096 addresses and must not overlap the other two.
  # Hint: /24 is 256 addresses, and every step down (/23, /22) doubles it.
  secondary_ip_range {
    range_name    = "services"
    ip_cidr_range = "10.30.0.0/20"
  }

  # Lets machines without a public address reach Google's own services, such
  # as Artifact Registry, without using the internet.
  private_ip_google_access = true
}

# Cloud NAT needs a router to belong to.
resource "google_compute_router" "main" {
  name    = "mini-assure"
  network = google_compute_network.main.id
  region  = var.region
}

# Lets machines without a public address open connections to the internet.
# Nobody on the internet can open a connection to them.
resource "google_compute_router_nat" "main" {
  name   = "mini-assure"
  router = google_compute_router.main.name
  region = var.region

  # Google picks the public address that the outside world sees.
  nat_ip_allocate_option = "AUTO_ONLY"
  # Cover the nodes and the pods.
  source_subnetwork_ip_ranges_to_nat = "ALL_SUBNETWORKS_ALL_IP_RANGES"
}
