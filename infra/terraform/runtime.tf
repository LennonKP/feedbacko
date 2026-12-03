resource "google_cloud_run_v2_service" "api" {
  count = var.deploy_runtime ? 1 : 0

  name                = "${var.app_name}-api"
  location            = var.region
  deletion_protection = false
  ingress             = "INGRESS_TRAFFIC_ALL"

  template {
    service_account                  = google_service_account.runtime.email
    timeout                          = "60s"
    max_instance_request_concurrency = 20

    scaling {
      min_instance_count = 0
      max_instance_count = var.max_instances
    }

    containers {
      image = var.image_uri

      ports {
        container_port = 8080
      }

      resources {
        cpu_idle          = true
        startup_cpu_boost = true
        limits = {
          cpu    = "1"
          memory = "512Mi"
        }
      }

      env {
        name  = "ADDR"
        value = ":8080"
      }
      env {
        name  = "WEB_ORIGIN"
        value = var.web_origin
      }
      env {
        name  = "S3_ENDPOINT"
        value = var.s3_endpoint
      }
      env {
        name  = "S3_REGION"
        value = "auto"
      }
      env {
        name  = "S3_BUCKET"
        value = var.s3_bucket
      }

      dynamic "env" {
        for_each = merge({
          DATABASE_URL  = local.secret_ids.database_url
          JWT_SECRET    = local.secret_ids.jwt_secret
          PROXY_SECRET  = local.secret_ids.proxy_secret
          S3_ACCESS_KEY = local.secret_ids.s3_access_key
          S3_SECRET_KEY = local.secret_ids.s3_secret_key
        }, local.billing_env)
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

      startup_probe {
        initial_delay_seconds = 0
        timeout_seconds       = 2
        period_seconds        = 2
        failure_threshold     = 10
        http_get {
          path = "/api/health"
        }
      }
    }
  }

  depends_on = [google_secret_manager_secret_iam_member.runtime]
}

resource "google_cloud_run_v2_service_iam_member" "public" {
  count = var.deploy_runtime ? 1 : 0

  project  = var.project_id
  location = google_cloud_run_v2_service.api[0].location
  name     = google_cloud_run_v2_service.api[0].name
  role     = "roles/run.invoker"
  member   = "allUsers"
}

resource "google_cloud_run_v2_job" "migrate" {
  count = var.deploy_runtime ? 1 : 0

  name                = "${var.app_name}-migrate"
  location            = var.region
  deletion_protection = false

  template {
    task_count  = 1
    parallelism = 1

    template {
      service_account = google_service_account.runtime.email
      timeout         = "300s"
      max_retries     = 1

      containers {
        image   = var.image_uri
        command = ["/app/migrate"]

        resources {
          limits = {
            cpu    = "1"
            memory = "512Mi"
          }
        }

        env {
          name  = "MIGRATIONS_DIR"
          value = "/app/db/migrations"
        }
        env {
          name = "DATABASE_URL"
          value_source {
            secret_key_ref {
              secret  = local.secret_ids.migration_database_url
              version = "latest"
            }
          }
        }
      }
    }
  }

  depends_on = [google_secret_manager_secret_iam_member.runtime]
}
