variable "project_id" {
  description = "ID do projeto GCP com faturamento habilitado."
  type        = string
}

variable "region" {
  description = "Região da API e do Artifact Registry."
  type        = string
  default     = "southamerica-east1"
}

variable "app_name" {
  description = "Prefixo dos recursos."
  type        = string
  default     = "feedbacko"
}

variable "image_uri" {
  description = "Imagem imutável publicada no Artifact Registry."
  type        = string
  default     = "us-docker.pkg.dev/cloudrun/container/hello"
}

variable "web_origin" {
  description = "Origem HTTPS exata do frontend, sem barra final."
  type        = string
  default     = "https://feedbacko.pages.dev"
}

variable "s3_endpoint" {
  description = "Endpoint S3 do Cloudflare R2."
  type        = string
  default     = "https://example.r2.cloudflarestorage.com"
}

variable "s3_bucket" {
  description = "Nome do bucket R2."
  type        = string
  default     = "feedbacko"
}

variable "deploy_runtime" {
  description = "Cria Cloud Run Service e Job depois que imagem e secrets existirem."
  type        = bool
  default     = false
}

variable "max_instances" {
  description = "Limite de instâncias para custo e conexões com PostgreSQL."
  type        = number
  default     = 3
}

variable "enable_billing" {
  description = "Habilita Mercado Pago e reconciliação agendada após preencher os dois secrets."
  type        = bool
  default     = false
}
