# Our private place for container images.
resource "google_artifact_registry_repository" "images" {
  repository_id = "mini-assure"
  location      = var.region
  format        = "DOCKER"
}

# Let the nodes download images from it, and nothing more.
resource "google_artifact_registry_repository_iam_member" "nodes_pull" {
  repository = google_artifact_registry_repository.images.name
  location   = google_artifact_registry_repository.images.location
  role       = "roles/artifactregistry.reader"
  member     = google_service_account.nodes.member
}

# The address to put in front of every image name.
output "registry" {
  value = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.images.repository_id}"
}
