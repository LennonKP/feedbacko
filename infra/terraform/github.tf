# GitHub Actions -> GCP sem chave JSON (Workload Identity Federation).
# Desligado por padrão; ative com github_repository = "dono/repo".

variable "github_repository" {
  description = "Repositório GitHub autorizado a publicar (dono/repo). Vazio desativa."
  type        = string
  default     = ""
}

variable "tf_state_bucket" {
  description = "Bucket do estado remoto; o deployer recebe acesso só a ele."
  type        = string
  default     = ""
}

locals {
  github_ci = var.github_repository != ""

  deployer_roles = toset([
    "roles/artifactregistry.admin",
    "roles/run.admin",
    "roles/iam.serviceAccountUser",
    "roles/iam.serviceAccountAdmin",
    "roles/secretmanager.admin",
    "roles/cloudscheduler.admin",
    "roles/serviceusage.serviceUsageAdmin",
    "roles/resourcemanager.projectIamAdmin",
    "roles/iam.workloadIdentityPoolAdmin",
  ])
}

resource "google_iam_workload_identity_pool" "github" {
  count = local.github_ci ? 1 : 0

  project                   = var.project_id
  workload_identity_pool_id = "github"
  display_name              = "GitHub Actions"
}

resource "google_iam_workload_identity_pool_provider" "github" {
  count = local.github_ci ? 1 : 0

  project                            = var.project_id
  workload_identity_pool_id          = google_iam_workload_identity_pool.github[0].workload_identity_pool_id
  workload_identity_pool_provider_id = "github-oidc"
  display_name                       = "GitHub OIDC"

  attribute_mapping = {
    "google.subject"        = "assertion.sub"
    "attribute.repository"  = "assertion.repository"
    "attribute.environment" = "assertion.environment"
  }

  # Só o environment "production" deste repositório pode trocar tokens.
  attribute_condition = "assertion.repository == '${var.github_repository}' && assertion.environment == 'production'"

  oidc {
    issuer_uri = "https://token.actions.githubusercontent.com"
  }
}

resource "google_service_account" "deployer" {
  count = local.github_ci ? 1 : 0

  project      = var.project_id
  account_id   = "${var.app_name}-deployer"
  display_name = "Feedbacko GitHub deployer"
}

resource "google_service_account_iam_member" "deployer_wif" {
  count = local.github_ci ? 1 : 0

  service_account_id = google_service_account.deployer[0].name
  role               = "roles/iam.workloadIdentityUser"
  member             = "principalSet://iam.googleapis.com/${google_iam_workload_identity_pool.github[0].name}/attribute.repository/${var.github_repository}"
}

resource "google_project_iam_member" "deployer" {
  for_each = local.github_ci ? local.deployer_roles : toset([])

  project = var.project_id
  role    = each.value
  member  = "serviceAccount:${google_service_account.deployer[0].email}"
}

resource "google_storage_bucket_iam_member" "deployer_state" {
  count = local.github_ci && var.tf_state_bucket != "" ? 1 : 0

  bucket = var.tf_state_bucket
  role   = "roles/storage.admin" # objectAdmin não lê a política IAM do bucket
  member = "serviceAccount:${google_service_account.deployer[0].email}"
}

output "github_wif_provider" {
  value = local.github_ci ? google_iam_workload_identity_pool_provider.github[0].name : null
}

output "github_deployer_service_account" {
  value = local.github_ci ? google_service_account.deployer[0].email : null
}
