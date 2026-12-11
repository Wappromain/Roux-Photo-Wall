# Roux Photo Wall

A digital photo wall for the Roux Institute in Portland, Maine. It plays a full screen slideshow of photos taken by members of the Roux Photography Club, each with a caption showing the photographer, the location, and a short line about the shot.

The wall is organized around a monthly theme. December's theme is **Christmas**. Until enough themed photos come in, the wall shuffles every other club photo and ends each pass with a "Christmas collection coming soon" card. As themed photos are added, the wall switches automatically to showing two themed photos for every other photo, with no code changes needed.

This MVP was built as the final project for a Cloud Computing with Go course, as a pilot before proposing the wall to Roux as an ongoing tool.

---

## Features

- Full screen slideshow with crossfades, captions, and a theme tag on each photo
- Theme first ordering with automatic fallback when a theme has no photos yet
- Random order on every pass, with new photos picked up between passes
- REST API for managing photos (GET, POST, PUT, DELETE)
- Graceful failure handling: an open wall keeps playing if the backend fails, and a fresh load shows a friendly message
- Structured JSON logging for every request
- CloudWatch metrics, dashboard, and an email alarm on server errors
- CI on every push: vet, race detector tests, coverage report, Docker build, and a live container smoke test

---

## Architecture

```
            Browser (display screen)
                    │
                    ▼
        EC2 (t3.micro, Amazon Linux 2023)
        └── Docker container: Go server ──────► DynamoDB (photo metadata)
                    │        │
                    │        └── /images/* redirect ──► S3 (photo files, public read)
                    │
                    └── JSON logs ──► CloudWatch Logs
                                         │
                                         ├── Metric filters ──► Dashboard
                                         └── Alarm ──► SNS ──► Email
```

| Component | Service | Why |
|---|---|---|
| App server | Go in Docker on EC2 | One small, predictable server; logs ship to CloudWatch through Docker's awslogs driver |
| Photo metadata | DynamoDB (on demand) | Serverless, near zero cost at school scale, safe concurrent writes, new fields need no migration |
| Photo files | S3 | Cheap, durable storage; only the `photos/` prefix is publicly readable |
| Logs and monitoring | CloudWatch | Logs, metrics, dashboard, and alarms in one place, built from the app's JSON logs |
| Alerts | SNS email | Alarm and recovery emails when server errors occur |
| CI | GitHub Actions | Tests, coverage, Docker build, and smoke test on every push |
| Access | IAM role | The server has no stored keys and can reach only one table and one log group |

---

## Project structure

```
cmd/server/          main.go (wiring and config), seed.go (local sample data)
internal/photos/     Photo model, Store interface, MemoryStore, DynamoStore, slideshow ordering
internal/api/        HTTP handlers, request logging middleware
web/                 index.html (slideshow page), embedded into the binary
deploy/              IAM policies, EC2 startup script, redeploy script, dashboard config
.github/workflows/   CI pipeline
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

`MemoryStore` is used for tests and local development. `DynamoStore` is used in production. `main.go` picks one based on the `STORE` environment variable, and the rest of the app never knows which it is using. Tests can also use a deliberately broken store to prove the API handles outages correctly.

---

## API

| Method | Route | Description | Responses |
|---|---|---|---|
| GET | `/healthz` | Health check | 200 |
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

This uses the in-memory store and serves images from the local `images/` folder. The `images/` folder is gitignored so member photos stay out of the repository.

### Running locally against AWS

```bash
aws login
eval "$(aws configure export-credentials --format env)"
AWS_REGION=us-east-2 STORE=dynamo SEED=true \
IMAGE_BASE_URL=https://<bucket>.s3.us-east-2.amazonaws.com \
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

On Linux and in CI, tests also run with the race detector (`go test -race`). Current coverage: 100% for `internal/photos`, over 90% for `internal/api`.

Tests cover store behavior, slideshow ordering and fallback, every API route and error code, request logging levels, DynamoDB error mapping (using a fake client, so CI never calls AWS), and 500 handling through a deliberately broken store.

---

## CI pipeline

Every push to `main` runs `.github/workflows/ci.yml`:

1. **test**: `go vet`, tests with the race detector, and a coverage table on the run summary page
2. **docker**: builds the image, starts it, and sends real requests to `/healthz` and `/api/slideshow`
3. **notify**: posts the result to Slack when the `SLACK_WEBHOOK_URL` secret is set

---

## Deployment (AWS, us-east-2)

One time setup, using files in `deploy/`:

1. S3 bucket with a public read policy on `photos/*`, then upload photos
2. DynamoDB table `roux-photos` with partition key `id` (string), on demand billing
3. CloudWatch log group `/roux-photo-wall` with 14 day retention
4. IAM role `roux-wall-ec2` using `ec2-trust.json` and `ec2-policy.json`, plus `AmazonSSMManagedInstanceCore`
5. Security group allowing port 80
6. EC2 `t3.micro` launched with `user-data.sh`, which installs Docker, clones this repo, builds the image, and runs it

### Redeploying

Push to `main`, then:

```bash
aws ssm send-command --instance-ids <instance-id> \
  --document-name AWS-RunShellScript \
  --parameters 'commands=["cd /opt/wall && git pull && bash deploy/redeploy.sh"]'
```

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

A failed request produces two lines: `request failed` explains why it failed, and `request` records what the user received. Users only ever see a generic `internal server error`, while the full cause stays in the private logs.

Follow logs live:

```bash
aws logs tail /roux-photo-wall --follow
```

### Metrics, dashboard, and alarm

Metric filters turn log lines into metrics in the `RouxPhotoWall` namespace:

- `RequestCount`: every request line
- `ErrorCount`: every `ERROR` line
- `LatencyMs`: the `duration_ms` field

The `RouxPhotoWall` CloudWatch dashboard shows requests per minute, server errors, p90 latency, and a live table of recent errors.

The `roux-wall-errors` alarm fires when one or more errors occur within a minute and emails the alert topic. A second email is sent when the alarm returns to OK.

### Testing the alarm

```bash
# break only DynamoDB access (logging still works)
aws iam put-role-policy --role-name roux-wall-ec2 --policy-name roux-wall-access \
  --policy-document file://deploy/ec2-policy-logs-only.json

# refresh the wall, watch errors and the alarm, then restore
aws iam put-role-policy --role-name roux-wall-ec2 --policy-name roux-wall-access \
  --policy-document file://deploy/ec2-policy.json
```

---

## Roadmap

- Slack notifications for the CloudWatch alarm
- Photo submission and moderation flow for club members (submitted, approved, rejected)
- DynamoDB index on theme for faster theme queries at larger scale
- HTTPS with a custom domain
- Automatic deploys from CI after tests pass
