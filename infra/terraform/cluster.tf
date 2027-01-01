# The cluster itself. Google runs its control plane, and our machines are in
# the node pool below.
resource "google_container_cluster" "main" {
  name = "mini-assure"
  # A zone, not a region: cheaper, but it goes down if that zone does.
  location = var.zone

  network    = google_compute_network.main.id
  subnetwork = google_compute_subnetwork.gke.id

  ip_allocation_policy {
    cluster_secondary_range_name  = "pods"
    services_secondary_range_name = "services"
  }

  private_cluster_config {
    # The nodes get no public address.
    enable_private_nodes = true
    # kubectl can still reach the cluster from your Mac, after a Google login.
    enable_private_endpoint = false
  }

  # Dataplane V2 enforces our NetworkPolicies. Without it, they are ignored.
  datapath_provider = "ADVANCED_DATAPATH"

  # Lets pods act as a Google identity without a key file. We use it later.
  workload_identity_config {
    workload_pool = "${var.project_id}.svc.id.goog"
  }

  # Google's own logging and monitoring. Off, because we will run Prometheus.
  logging_service    = "none"
  monitoring_service = "none"
  # "none" still leaves some metric groups on, and the managed Prometheus that
  # collects them. Turn off both.
  monitoring_config {
    enable_components = []
    managed_prometheus {
      enabled = false
    }
  }

  # Google updates Kubernetes for us, after a version has proved stable.
  release_channel {
    channel = "REGULAR"
  }

  # GKE insists on a first node pool. Delete it at once and use our own.
  remove_default_node_pool = true
  initial_node_count       = 1

  # Lets "terraform destroy" delete the cluster. A bank would set this to true.
  deletion_protection = false
}

# The identity of the machines, with only the role that GKE nodes need.
resource "google_service_account" "nodes" {
  account_id   = "mini-assure-nodes"
  display_name = "mini-assure GKE nodes"
}

resource "google_project_iam_member" "nodes" {
  project = var.project_id
  role    = "roles/container.defaultNodeServiceAccount"
  member  = google_service_account.nodes.member
}

# The machines our pods run on.
resource "google_container_node_pool" "spot" {
  name       = "spot"
  cluster    = google_container_cluster.main.id
  node_count = 1

  node_config {
    # 2 CPUs and 8 GB of memory.
    machine_type = "e2-standard-2"
    # Much cheaper, but Google can take the machine back at any time.
    spot = true

    disk_type    = "pd-standard"
    disk_size_gb = 30

    service_account = google_service_account.nodes.email
    # Access is decided by the role above, not by this older setting.
    oauth_scopes = ["https://www.googleapis.com/auth/cloud-platform"]

    # Pods cannot use the identity of the machine they run on.
    workload_metadata_config {
      mode = "GKE_METADATA"
    }
  }
}
