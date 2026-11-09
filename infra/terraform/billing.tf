locals {
  billing_env = var.enable_billing ? {
    MERCADOPAGO_ACCESS_TOKEN   = local.secret_ids.mercadopago_access_token
    MERCADOPAGO_WEBHOOK_SECRET = local.secret_ids.mercadopago_webhook_secret
  } : {}
  billing_runtime = var.deploy_runtime && var.enable_billing
}

resource "google_cloud_run_v2_job" "billing" {
  count               = local.billing_runtime ? 1 : 0
  name                = "${var.app_name}-billing"
  location            = var.region
  deletion_protection = false
  template {
    task_count  = 1
    parallelism = 1
    template {
      service_account = google_service_account.runtime.email
      timeout         = "300s"
      max_retries     = 2
      containers {
        image   = var.image_uri
        command = ["/app/reconcile-billing"]
        resources {
          limits = { cpu = "1", memory = "512Mi" }
        }
        dynamic "env" {
          for_each = merge(local.billing_env, { DATABASE_URL = local.secret_ids.database_url })
          content {
            name = env.key
            value_source {
              secret_key_ref {
                secret  = env.value
                version = "latest"
              }
            }
          }
        }
      }
    }
  }
  depends_on = [google_secret_manager_secret_iam_member.runtime]
}

resource "google_service_account" "billing_scheduler" {
  count        = local.billing_runtime ? 1 : 0
  account_id   = "${var.app_name}-billing-cron"
  display_name = "Feedbacko billing scheduler"
  depends_on   = [google_project_service.required]
}

resource "google_cloud_run_v2_job_iam_member" "billing_scheduler" {
  count    = local.billing_runtime ? 1 : 0
  project  = var.project_id
  location = var.region
  name     = google_cloud_run_v2_job.billing[0].name
  role     = "roles/run.invoker"
  member   = "serviceAccount:${google_service_account.billing_scheduler[0].email}"
}

resource "google_cloud_scheduler_job" "billing" {
  count            = local.billing_runtime ? 1 : 0
  name             = "${var.app_name}-billing"
  region           = var.region
  schedule         = "*/5 * * * *"
  time_zone        = "Etc/UTC"
  attempt_deadline = "60s"
  retry_config {
    retry_count = 3
  }
  http_target {
    http_method = "POST"
    uri         = "https://run.googleapis.com/v2/projects/${var.project_id}/locations/${var.region}/jobs/${google_cloud_run_v2_job.billing[0].name}:run"
    body        = base64encode("{}")
    headers     = { "Content-Type" = "application/json" }
    oauth_token {
      service_account_email = google_service_account.billing_scheduler[0].email
    }
  }
  depends_on = [google_project_service.required, google_cloud_run_v2_job_iam_member.billing_scheduler]
}
