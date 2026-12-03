# Operação em produção

## Infraestrutura

```text
Navegador
   │
   ▼
Cloudflare Pages + Function /api/*
   │
   ▼
Cloud Run API (southamerica-east1)
   ├── Neon PostgreSQL (São Paulo)
   └── Cloudflare R2 (imagens privadas)
```

- O Pages hospeda o React e encaminha `/api/*` ao Cloud Run, adicionando o
  segredo do proxy.
- O Cloud Run escala de zero a três instâncias. A API usa a conexão pooled do
  Neon e o Job de migrations usa a conexão direta.
- O navegador envia imagens e vídeos diretamente ao R2 por URL pré-assinada. O bucket é
  privado e uploads temporários expiram em um dia.
- JWT, segredo do proxy e credenciais R2 ficam no Secret Manager. Senhas de
  usuários ficam apenas como hashes PBKDF2 no PostgreSQL.
- `.env.deploy`, `.neon` e o estado remoto do Terraform contêm a configuração
  operacional e não devem ser versionados.

## Criar ou atualizar um usuário

Contas administrativas são criadas por comando; convidados também podem criar conta pelo convite. Veja [times e convites](TEAMS_OPERATIONS.md) para concessão de planos e configuração de SMTP/worker. Para o banco local, com os containers iniciados:

```bash
make create-user
```

Para o Neon de produção:

```bash
make create-user TARGET=production
```

O comando solicita interativamente:

1. nome da pessoa;
2. e-mail usado no login;
3. senha com pelo menos 12 caracteres — a digitação fica oculta;
4. nome do estúdio;
5. identificador do estúdio, como `estudio-mare`.

Usar novamente o mesmo e-mail troca nome e senha. A interface permite selecionar times e o comando preserva os demais vínculos da conta. Ele não transfere a propriedade de um time que já tenha outro dono. Um identificador novo cria um tenant. A operação é
transacional.

Para automação, as mesmas entradas podem ser fornecidas por `ACCOUNT_NAME`,
`ACCOUNT_EMAIL`, `ACCOUNT_PASSWORD`, `TENANT_NAME` e `TENANT_SLUG`.

## Publicar uma nova versão

Carregue a configuração local e defina uma tag imutável:

```bash
set -a
source .env.deploy
set +a
IMAGE_URI="${GCP_REGION}-docker.pkg.dev/${GCP_PROJECT_ID}/${APP_NAME}/api:$(date -u +%Y%m%d-%H%M%S)"
```

Publique backend, migrations e frontend:

```bash
gcloud builds submit . --project="$GCP_PROJECT_ID" --tag="$IMAGE_URI"
terraform -chdir=infra/terraform apply -var="deploy_runtime=true" -var="image_uri=$IMAGE_URI"
gcloud run jobs execute "${APP_NAME}-migrate" --region="$GCP_REGION" --project="$GCP_PROJECT_ID" --wait
pnpm --dir web build
pnpm --dir web exec wrangler pages deploy dist --project-name="$CF_PAGES_PROJECT" --branch=main
```

Antes de aplicar, use `terraform -chdir=infra/terraform plan` quando houver
mudança de infraestrutura. Migrations devem ser compatíveis com a revisão
anterior durante a troca gradual do Cloud Run.

## Assinaturas

A configuração opcional `enable_billing=true` injeta os secrets do Mercado Pago e cria a reconciliação agendada para funcionar mesmo com escala a zero. Preencha os secrets e aplique a migration de cobrança antes de habilitar. Veja [MERCADOPAGO.md](MERCADOPAGO.md) para configuração, homologação e operação.

## Diagnóstico essencial

```bash
curl -fsS https://feedbacko.pages.dev/api/health
gcloud run services logs read feedbacko-api --region=southamerica-east1
docker compose logs postgres minio
```

Ao trocar o domínio público, atualize `web_origin` no Terraform e a origem
permitida no CORS do R2.
