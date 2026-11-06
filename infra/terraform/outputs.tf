output "artifact_registry_repository" {
  value = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.app.repository_id}"
}

output "service_url" {
  value = var.deploy_runtime ? google_cloud_run_v2_service.api[0].uri : null
}

output "migration_command" {
  value = var.deploy_runtime ? "gcloud run jobs execute ${google_cloud_run_v2_job.migrate[0].name} --region ${var.region} --project ${var.project_id} --wait" : null
}

output "runtime_service_account" {
  value = google_service_account.runtime.email
}
