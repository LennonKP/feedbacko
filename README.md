# Feedbacko

Feedbacko is a review workspace for designers and their clients. A creator uploads an image or video, chooses who needs to review it, and sends it for approval. Reviewers can comment and request changes. Each review round preserves the version of the work and the decisions made on it.

The project started with a practical goal: keep creative work, feedback, and approval history in one place.

![The second review round shows the approved artwork and reviewer decision](docs/images/review-round.png)

## Try it locally

Requires Go 1.25+, Node.js 22+, pnpm 12+, Docker Compose, and Make.

```sh
make install
make demo
```

Open [localhost:5173](http://localhost:5173), then follow the [demo walkthrough and sample accounts](docs/DEMO.md). Try the same delivery as a creator and a reviewer to see how each role works. The demo uses sample work, a separate PostgreSQL database and MinIO bucket, and a [local mail inbox](http://localhost:18025). Billing is disabled in this environment.

Press Ctrl+C to stop the app and run `make demo-stop` to stop the demo containers and keep their data.

## How it works

- **Review rounds.** Creators submit work to selected reviewers. The current approval state is derived from their decisions, and previous rounds remain available for comparison.
- **Team access.** Invitations and roles determine who can create work, review it, or see a restricted delivery. Reviewers can join without a paid plan.
- **Media uploads.** Browsers upload directly to S3-compatible storage using presigned URLs. The Go API checks the upload before attaching it to a delivery.
- **Billing.** The optional Mercado Pago integration creates subscriptions and reconciles webhook events and payments in PostgreSQL. The renewal job can run on Cloud Run through Cloud Scheduler.

The API is written in Go, with PostgreSQL for application data and explicit adapters for storage, mail, and payments. The frontend uses React, TypeScript, and TanStack Router. The deployment setup uses Cloud Run and Terraform on Google Cloud, Cloudflare Pages and R2, and Neon PostgreSQL.

## Development

```sh
make install
make dev
make test
make build
```

Use `make create-user` for a local account outside the demo and `make stop` to stop local infrastructure. See [environment defaults](.env.example), [team and permission rules](docs/TEAMS_OPERATIONS.md), [API behavior](docs/API_CONTRACT.md), [deployment](docs/DEPLOY_GCP.md), [CI/CD](docs/CI_CD.md), and [billing setup](docs/MERCADOPAGO.md).
