locals {
  services = toset([
    "artifactregistry.googleapis.com",
    "cloudresourcemanager.googleapis.com",
    "cloudbuild.googleapis.com",
    "cloudscheduler.googleapis.com",
    "iam.googleapis.com",
    "run.googleapis.com",
    "secretmanager.googleapis.com",
  ])

  secret_ids = {
    database_url               = "${var.app_name}-database-url"
    migration_database_url     = "${var.app_name}-migration-database-url"
    jwt_secret                 = "${var.app_name}-jwt-secret"
    proxy_secret               = "${var.app_name}-proxy-secret"
    s3_access_key              = "${var.app_name}-s3-access-key"
    s3_secret_key              = "${var.app_name}-s3-secret-key"
    mercadopago_access_token   = "${var.app_name}-mercadopago-access-token"
    mercadopago_webhook_secret = "${var.app_name}-mercadopago-webhook-secret"
  }
}

resource "google_project_service" "required" {
  for_each = local.services

  project            = var.project_id
  service            = each.value
  disable_on_destroy = false
}

resource "google_artifact_registry_repository" "app" {
  location      = var.region
  repository_id = var.app_name
  description   = "Imagens de container do Feedbacko"
  format        = "DOCKER"

  depends_on = [google_project_service.required]
}

resource "google_service_account" "runtime" {
  account_id   = "${var.app_name}-runtime"
  display_name = "Feedbacko Cloud Run runtime"

  depends_on = [google_project_service.required]
}

resource "google_secret_manager_secret" "runtime" {
  for_each = local.secret_ids

  secret_id = each.value
  replication {
    auto {}
  }

  depends_on = [google_project_service.required]
}

resource "google_secret_manager_secret_iam_member" "runtime" {
  for_each = google_secret_manager_secret.runtime

  secret_id = each.value.id
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.runtime.email}"
}
