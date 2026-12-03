# CI/CD

Dois workflows em `.github/workflows`:

| Workflow | Quando roda | O que faz |
|---|---|---|
| `ci.yml` | Todo pull request e push em `master`/`main` | Go (gofmt, vet, testes com `-race`), migrations e testes de integração em PostgreSQL real, `tsc` e build do React, Playwright (desktop e mobile) na demo isolada, build da imagem Docker, `terraform fmt` e `validate` |
| `deploy.yml` | Manual (Actions → **Deploy produção** → Run workflow) | Imagem com tag = SHA do commit → migrations no Cloud Run Job → `terraform apply` com a nova imagem → build e deploy no Cloudflare Pages → smoke test em `/api/health` |

O deploy usa o environment `production` do GitHub, que exige aprovação manual, e autentica no GCP por Workload Identity Federation, sem chave JSON. Só esse environment, deste repositório, consegue trocar o token do GitHub por credenciais do GCP.

## Configuração única

1. Criar o pool OIDC e a conta de serviço de deploy (`infra/terraform/github.tf`):

   ```bash
   set -a; source .env.deploy; set +a
   terraform -chdir=infra/terraform apply \
     -var="github_repository=LennonKP/feedbacko" \
     -var="tf_state_bucket=$TF_STATE_BUCKET" \
     -target=google_iam_workload_identity_pool.github \
     -target=google_iam_workload_identity_pool_provider.github \
     -target=google_service_account.deployer \
     -target=google_service_account_iam_member.deployer_wif \
     -target=google_project_iam_member.deployer \
     -target=google_storage_bucket_iam_member.deployer_state
   terraform -chdir=infra/terraform output
   ```

   Depois disso, adicione `github_repository` e `tf_state_bucket` ao `terraform.auto.tfvars` para que os próximos `apply` mantenham esses recursos.

2. No GitHub, em **Settings → Environments**, crie `production` com revisor obrigatório e cadastre:

   | Variável | Origem |
   |---|---|
   | `GCP_PROJECT_ID`, `GCP_REGION`, `TF_STATE_BUCKET`, `WEB_ORIGIN`, `S3_ENDPOINT`, `S3_BUCKET`, `CF_ACCOUNT_ID`, `CF_PAGES_PROJECT` | `.env.deploy` |
   | `ENABLE_BILLING` | `true` ou `false`, como no tfvars |
   | `GCP_WIF_PROVIDER` | output `github_wif_provider` |
   | `GCP_DEPLOYER_SA` | output `github_deployer_service_account` |

   Secret: `CLOUDFLARE_API_TOKEN`, com permissão **Cloudflare Pages: Edit**.

## Publicar e reverter

- Publicar: rode **Deploy produção** com o branch, tag ou commit em `ref`.
- Reverter: rode o mesmo workflow com o commit anterior. Migrations são só de avanço, então precisam continuar compatíveis com a versão anterior.
- A conta de deploy tem papéis amplos no projeto porque o Terraform gerencia IAM, secrets e APIs. O acesso é limitado pelo environment com aprovação.
