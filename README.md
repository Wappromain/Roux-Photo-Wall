# Roux Photo Wall

A digital photo wall for the Roux Institute in Portland, Maine. It plays a full screen slideshow of photos taken by members of the Roux Photography Club, each with a caption showing the photographer, the location, and a short line about the shot.

**Live:** https://ro-dcc807ba183b4fca8b195c97fed69d97.ecs.us-east-2.on.aws
(the address changes if the service is recreated; see [Pausing to save cost](#pausing-to-save-cost))

The wall is organized around a monthly theme. December's theme is **Christmas**. Until enough themed photos come in, the wall shuffles every other club photo and ends each pass with a "Christmas collection coming soon" card. As themed photos are added, the wall switches automatically to showing two themed photos for every other photo, with no code changes needed.

This MVP was built as the final project for a Cloud Computing with Go course, as a pilot before proposing the wall to Roux as an ongoing tool.

**Presentation:** [docs/Roux_Photo_Wall.pptx](docs/Roux_Photo_Wall.pptx)  ·  **Plan:** [docs/plan.md](docs/plan.md)  ·  **User stories:** [docs/user-stories.md](docs/user-stories.md)

---

## Architecture

![Roux Photo Wall architecture](docs/architecture.png)

This diagram is the source of truth for the system's shape. (`docs/architecture.svg` is the editable version.)

| Component | Service | Why |
|---|---|---|
| App | Go in Docker on **ECS Fargate**, through **ECS Express Mode** | No servers to manage; health checked, self healing, scales from 1 to 2 tasks |
| Entry point | Application Load Balancer (created by Express Mode) | Public **HTTPS** address; only sends traffic to tasks passing `/healthz` |
| Photo metadata | DynamoDB (on demand) | Near zero cost at school scale, safe concurrent writes, new fields need no migration |
| Photo files | S3 | Cheap, durable storage; only the `photos/` prefix is publicly readable |
| Images | ECR | One image per commit, scanned on push |
| Logs and monitoring | CloudWatch | Logs, metrics, dashboard and alarm, all built from the app's JSON logs |
| Alerts | SNS email | Alarm and recovery emails when server errors occur |
| CI/CD | GitHub Actions | Tests, builds and deploys every push to `main` |
| Access | IAM roles + GitHub OIDC | No access keys stored anywhere |

### No stored keys

Every part of the system gets short lived credentials from an IAM role:

| Role | Used by | Allows |
|---|---|---|
| `roux-wall-ecs-task` | The Go app | Four DynamoDB actions on the `roux-photos` table |
| `roux-wall-ecs-execution` | ECS | Pulling the image from ECR and writing logs |
| `roux-wall-ecs-infra` | ECS Express Mode | Managing the load balancer, scaling and networking |
| `roux-wall-github-actions` | GitHub Actions (OIDC) | Pushing to this ECR repository and deploying the service; trusted only for `main` of this repository |

Because logging belongs to the execution role, removing the app's database access can never hide its own errors.

---

## Features

- Full screen slideshow with crossfades, captions, and a theme tag on each photo
- Theme first ordering with automatic fallback when a theme has no photos yet
- Random order on every pass, with new photos picked up between passes
- REST API for managing photos (GET, POST, PUT, DELETE)
- Graceful failure handling: an open wall keeps playing if the backend fails, and a fresh load shows a friendly message
- Structured JSON logging for every request
- CloudWatch metrics, dashboard, and an email alarm on server errors
- Push to `main` and the new version is tested, built and live on ECS within minutes

---

## Project structure

```
cmd/server/          main.go (wiring and config), seed.go (local sample data)
internal/photos/     Photo model, Store interface, MemoryStore, DynamoStore, slideshow ordering
internal/api/        HTTP handlers, request logging middleware
web/                 index.html (slideshow page), embedded into the binary
deploy/              ECS task definition, IAM policies, service script, dashboard config
docs/                Architecture diagram
.github/workflows/   CI/CD pipeline
Dockerfile           Two stage build into a small distroless image
```

### Key design: the Store interface

All photo storage goes through one interface:

```go
type Store interface {
    List(ctx context.Context, theme string) ([]Photo, error)
    Get(ctx context.Context, id string) (Photo, error)
    Create(ctx context.Context, p Photo) error
    Update(ctx context.Context, p Photo) error
    Delete(ctx context.Context, id string) error
}
```

`MemoryStore` is used for tests and local development. `DynamoStore` is used in production. `main.go` picks one based on the `STORE` environment variable, and the rest of the app never knows which it is using. Tests also use a deliberately broken store to prove the API handles outages correctly.

---

## API

| Method | Route | Description | Responses |
|---|---|---|---|
| GET | `/healthz` | Health check (used by the load balancer) | 200 |
| GET | `/api/slideshow` | Ordered slides for the display | 200, 500 |
| GET | `/api/photos?theme=` | List photos, optionally by theme | 200, 500 |
| GET | `/api/photos/{id}` | Get one photo | 200, 404, 500 |
| POST | `/api/photos` | Add a photo | 201, 400, 409, 500 |
| PUT | `/api/photos/{id}` | Update a photo | 200, 400, 404, 500 |
| DELETE | `/api/photos/{id}` | Remove a photo | 204, 404, 500 |

Example photo:

```json
{
  "id": "ne-1",
  "theme": "Views of the City",
  "photographer": "Kai Tse Yang",
  "location": "Portland Head Light",
  "caption": "Late Morning Lighthouse Views",
  "imageKey": "photos/ne-1.jpg"
}
```

---

## Running locally

Requirements: Go 1.22 or newer.

1. Put a few photos in `images/photos/` (for example `ne-1.jpg`) and match them in `cmd/server/seed.go`.
2. Run:

```bash
go run ./cmd/server
```

3. Open http://localhost:8080

This uses the in-memory store and serves images from the local `images/` folder, which is gitignored so member photos stay out of the repository.

### Running locally against AWS

```bash
aws login
eval "$(aws configure export-credentials --format env)"
AWS_REGION=us-east-2 STORE=dynamo \
IMAGE_BASE_URL=https://roux-photo-wall-wappromain.s3.us-east-2.amazonaws.com \
go run ./cmd/server
```

### Configuration

| Variable | Default | Purpose |
|---|---|---|
| `PORT` | `8080` | HTTP port |
| `STORE` | memory | Set to `dynamo` to use DynamoDB |
| `DYNAMO_TABLE` | `roux-photos` | DynamoDB table name |
| `SEED` | unset | Set to `true` to load seed photos into DynamoDB |
| `IMAGE_BASE_URL` | unset | S3 base URL; if unset, images are served from `./images` |
| `THEME_KEY` | `christmas` | Theme value to match (case insensitive) |
| `THEME_LABEL` | `Christmas` | Theme name shown on screen |

---

## Testing

```bash
go test -cover ./...
```

CI also runs the race detector (`go test -race`). Coverage is 90% to 100% across the `photos` and `api` packages.

Tests cover store behavior, slideshow ordering and fallback, every API route and error code, request logging levels, DynamoDB error mapping (using a fake client, so CI never calls AWS), and 500 handling through a deliberately broken store.

---

## CI/CD

Every push to `main` runs `.github/workflows/ci.yml`:

1. **test**: `go vet`, tests with the race detector, and a coverage table on the run summary page
2. **docker**: builds the image, starts it, and sends real requests to `/healthz` and `/api/slideshow`
3. **push-image**: signs in to AWS through OIDC and pushes the image to ECR, tagged with the commit ID and `latest`
4. **deploy**: registers a new task definition revision for that commit, points the Express Mode service at it, waits until the service is stable, then checks the live `/healthz`
5. **terraform**: `terraform fmt -check` and `validate` on every push; on `main` it also runs `terraform plan` and shows the result on the run summary page
6. **notify**: posts one Slack message with the result of every job and a link to the run (skipped if the `SLACK_WEBHOOK_URL` secret is not set)

The test job also runs the Python unit tests for the Slack notifier (`infra/lambda`). An image that fails its tests never reaches ECR, and every running version maps to an exact commit. Pull requests run the test, docker and terraform checks only.

To see what is running:

```bash
aws ecs describe-express-gateway-service \
  --service-arn arn:aws:ecs:us-east-2:078852545386:service/default/roux-photo-wall \
  --query "service.activeConfigurations[].taskDefinitionArn" --output text
```

---

## AWS setup (us-east-2)

All of these resources are defined in Terraform in [`infra/`](infra/README.md), which also explains first time setup, pausing the wall and rebuilding from scratch. The JSON files in `deploy/` are kept for reference and for the CI deploy job (`task-definition.json`).

| Resource | Name | Files |
|---|---|---|
| S3 bucket | `roux-photo-wall-wappromain` | `bucket-policy.json` in the repo root (public read on `photos/*`) |
| DynamoDB table | `roux-photos` (partition key `id`, on demand) | |
| CloudWatch log group | `/roux-photo-wall` (14 day retention) | |
| ECR repository | `roux-photo-wall` (scan on push) | |
| GitHub OIDC role | `roux-wall-github-actions` | `github-oidc-trust.json`, `github-ecr-push-policy.json`, `github-ecs-deploy-policy.json` |
| ECS roles | `roux-wall-ecs-execution`, `roux-wall-ecs-infra`, `roux-wall-ecs-task` | `ecs-tasks-trust.json`, `ecs-infra-trust.json`, `ecs-task-policy.json` |
| Task definition | `roux-photo-wall` | `task-definition.json` |
| ECS Express Mode service | `roux-photo-wall` in cluster `default` | `infra/ecs.tf` |
| Dashboard | `RouxPhotoWall` | `dashboard.json` |
| Slack notifier | Lambda `roux-wall-slack`, subscribed to `roux-wall-alerts` | `infra/slack.tf`, `infra/lambda/slack_notify.py` |

**Note on the OIDC trust policy:** GitHub's token subject includes permanent owner and repository IDs (`repo:Wappromain@55459781/Roux-Photo-Wall@1491949811:ref:refs/heads/main`), so the trust policy must match that exact string. The trust policy also allows `sts:TagSession`, which the credentials action requires.

### Pausing to save cost

The load balancer costs money every hour, even with no visitors. To pause the wall between demos, remove only the Express Mode service; the data, images, roles and monitoring all stay:

```bash
cd infra
terraform destroy -target=aws_ecs_express_gateway_service.wall
```

To bring it back, run `terraform apply`. Deployment takes about 5 to 10 minutes, and the service gets a **new URL**, shown by `terraform output wall_url`.

---

## Monitoring

### Logs

Every request writes one JSON line:

```json
{"time":"...","level":"INFO","msg":"request","method":"GET","path":"/api/slideshow","status":200,"duration_ms":42}
```

| Field | Meaning |
|---|---|
| `level` | `INFO` for success, `WARN` for 4xx client errors, `ERROR` for 5xx server errors |
| `msg` | `request` for the access log line, `request failed` for the detailed cause of a 5xx |
| `path`, `method` | What was requested |
| `status` | HTTP status returned |
| `duration_ms` | How long the request took |
| `error` | The underlying cause (only on `request failed` lines) |

A failed request produces two lines: `request failed` explains why it failed, and `request` records what the user received. Users only ever see a generic `internal server error`; the full cause stays in the private logs. Log streams are named `ecs/Main/<task id>`, so each line shows which task wrote it.

```bash
aws logs tail /roux-photo-wall --follow
```

### Metrics, dashboard and alarm

Metric filters turn log lines into metrics in the `RouxPhotoWall` namespace:

- `RequestCount`: every request line except load balancer health checks (`/healthz`)
- `ErrorCount`: every `ERROR` line
- `LatencyMs`: the `duration_ms` field, also excluding health checks

The `RouxPhotoWall` dashboard shows requests per minute, server errors, p90 latency, and a live table of recent errors.

The `roux-wall-errors` alarm fires when one or more errors occur within a minute and emails the `roux-wall-alerts` SNS topic. A second email is sent when it returns to OK. Missing data counts as not breaching, so a quiet night never triggers it.

### Slack alerts

The same alarm also reaches Slack. A small Python Lambda (`roux-wall-slack`) is subscribed to the `roux-wall-alerts` topic and posts every ALARM and OK change, with the reason and a link to the dashboard. CI results reach the same channel through the notify job.

The webhook URL is a secret, so it is never stored in code or in Terraform state. It lives in two places, set once by hand:

```bash
export MSYS_NO_PATHCONV=1   # Git Bash only: stops /roux-photo-wall being turned into a Windows path
read -s URL                 # paste the webhook URL, then press Enter
gh secret set SLACK_WEBHOOK_URL --body "$URL"
aws ssm put-parameter --name /roux-photo-wall/slack-webhook --type SecureString --value "$URL" --overwrite
unset URL
```

To test without breaking anything:

```bash
aws cloudwatch set-alarm-state --alarm-name roux-wall-errors --state-value ALARM --state-reason "Slack test"
```

Slack shows an ALARM message, then an OK message a minute or two later when the alarm checks itself again.

### Failure drill

Remove only the app's database access; logging keeps working because it uses a different role:

```bash
# break
aws iam delete-role-policy --role-name roux-wall-ecs-task --policy-name dynamo-access

# refresh /api/slideshow a few times, then watch the errors arrive
aws logs tail /roux-photo-wall --since 5m | grep ERROR

# restore
aws iam put-role-policy --role-name roux-wall-ecs-task \
  --policy-name dynamo-access --policy-document file://deploy/ecs-task-policy.json
```

Expected: `AccessDeniedException` errors in the logs, the error chart rising on the dashboard, an ALARM email within about two minutes, and an OK email after access is restored.

---

## Roadmap

Planned work is tracked in this repository's GitHub Issues and Project board, including:

- Display sized copies of photos for faster loading
- Posted timestamps and seasonal themes
- A React site where students browse by theme or photographer, like and comment, and submit photos for moderation
