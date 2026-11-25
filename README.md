# mini-assure

A small AI assurance platform: it red-teams a deliberately weak bank chatbot, scores each reply with an ML validator, stores results for audit, and deploys with Terraform, Helm and CI/CD.

The full README (architecture diagram, how to run, design decisions) comes in Phase 6.

## Folder map

| Folder | Will hold |
| --- | --- |
| `services/api` | Go API: `POST /runs` starts a red-team run, `GET /runs/{id}` returns results |
| `services/validator` | Python FastAPI service that loads the champion model from MLflow and returns a risk score |
| `services/target-bot` | The deliberately weak "bank assistant" we attack |
| `services/runner` | Kubernetes Job that sends attack prompts, gets scores, and writes results to Postgres |
| `ml/` | Training, evaluation and registration of the validator model |
| `deploy/helm/mini-assure` | One Helm chart for everything, with values files per environment |
| `infra/terraform` | GCP infrastructure: network, GKE, Artifact Registry, Workload Identity |
| `.github/workflows` | CI/CD: test, build, scan, push, deploy |
