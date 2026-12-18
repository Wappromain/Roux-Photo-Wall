# Roux Photo Wall: User Stories

**Epic:** As a member of the Roux community, I want photos from the Roux Photography Club rotating on a lobby screen, each credited to its photographer, so our work has an audience on campus.

Every story is phrased so its acceptance criteria can be typed into a test before any code exists. Stories come from the original test first backlog, adapted to the architecture that was built (ECS, DynamoDB, S3). The **Origin** column gives each story's ID in that backlog, or *new* for stories added during the build.

## FND: Foundation and delivery

| ID | Story | Acceptance criteria (test first) | Test | Phase | Pts | Status | Origin |
|---|---|---|---|---|---|---|---|
| FND1 | As a developer, I need a Go module with a CI workflow so every push is tested | On every push, go vet and go test with the race detector must pass; the run summary shows a coverage table | CI | PoC | 2 | Done | FND1 |
| FND2 | As a developer, I need every AWS resource defined in Terraform so the stack can be rebuilt with one command | terraform apply on an empty account yields a working wall; terraform plan on the live stack shows no changes | Integration | MVP | 3 | Done | PW-1 |
| FND3 | As a developer, I need remote Terraform state with locking so applies are safe from any machine | State lives in a versioned, encrypted S3 backend with a lock file; a second concurrent apply waits or fails | Integration | MVP | 2 | Done | FND2 |
| FND4 | As a developer, I need CI to run terraform fmt, validate and plan so infrastructure changes are reviewed | Every push runs terraform fmt and validate, and invalid HCL fails the build; a push to main shows the plan in the run summary | CI | MVP | 2 | Done | FND3 |
| FND5 | As a developer, I need each push to main built into one container image and deployed to ECS so code ships without manual steps | A push to main registers a new task definition revision and the service becomes stable on it; a failing test pushes nothing to ECR | CI | MVP | 3 | Done | FND4 |
| FND6 | As a developer, I need CI to sign in to AWS without stored keys so a leaked secret cannot expose the account | GitHub Actions assumes an IAM role through OIDC, trusted only for main of this repository; the repository holds no AWS keys | CI | MVP | 2 | Done | new |
| FND7 | As a new contributor, I need a README with run and deploy instructions so I can run the project without asking | Following the README alone, the wall runs locally and the deploy and failure drill steps work | Manual | MVP | 1 | Done | new |

## DAT: Photo data

| ID | Story | Acceptance criteria (test first) | Test | Phase | Pts | Status | Origin |
|---|---|---|---|---|---|---|---|
| DAT1 | As an organizer, I need a record for each photo so it can be shown with its details | A record holds id, theme, photographer, location, caption and image key; the memory and DynamoDB stores pass the same tests | Unit | PoC | 2 | Done | PRC5 |
| DAT2 | As an organizer, I need to add, edit and remove photos through an API so the wall updates without a redeploy | POST, PUT and DELETE /api/photos return 201, 200 and 204; bad input returns 400, a missing photo 404, a duplicate 409 | Unit | PoC | 3 | Done | new |
| DAT3 | As an organizer, I need concurrent edits never to overwrite each other so captions stay correct | Creating an existing id returns 409 and updating a missing id returns 404, enforced by DynamoDB conditional writes | Unit | MVP | 2 | Done | new |
| DAT4 | As a viewer, I need photos resized to at most 1920 px so the wall loads fast on campus Wi-Fi | Given a 4032 px original, the display copy is at most 1920 px on its long edge and the original is kept | Unit | MVP | 2 | To do | PRC2 |

## WAL: Wall display

| ID | Story | Acceptance criteria (test first) | Test | Phase | Pts | Status | Origin |
|---|---|---|---|---|---|---|---|
| WAL1 | As a viewer, I need a slideshow feed so the screen knows what to show | GET /api/slideshow returns the theme, an optional banner and an ordered list of slides | Unit | PoC | 2 | Done | WAL1 |
| WAL2 | As a viewer, I need the month's theme shown first so the wall matches the season | With themed photos: two themed, then one other, repeating. With none: every photo shuffled, then a coming soon card | Unit | PoC | 2 | Done | new |
| WAL3 | As a viewer, I need the wall to rotate photos full screen so it runs unattended | The page advances every 8 seconds with no input, full screen in a browser on the lobby desktop that drives the first floor TV | E2E | PoC | 2 | Done | WAL3 |
| WAL4 | As a viewer, I need new photos to appear without a reload so the wall stays fresh | The page checks for photos every 5 minutes and adds new ones at the end of the current pass | E2E | PoC | 2 | Done | WAL4 |
| WAL5 | As a photographer, I need my name, location and caption shown so I am recognized | The overlay shows the theme tag, caption, photographer and location as escaped text | E2E | MVP | 1 | Done | WAL5 |
| WAL6 | As a viewer, I need the wall to keep running if the API fails so the screen never goes blank | On a failed check the open wall keeps rotating; a fresh visitor sees a short break message | E2E | MVP | 1 | Done | WAL6 |
| WAL7 | As a viewer, I need the wall served over HTTPS from healthy servers so the lobby browser can trust it | The load balancer serves HTTPS and only sends traffic to tasks passing /healthz; a failed task is replaced | Integration | MVP | 2 | Done | new |
| WAL8 | As a viewer, I need photos served without the bucket being writable or listable so they stay safe | Only objects under photos/ are publicly readable; listing, upload and delete are refused | Integration | PoC | 1 | Done | WAL2 |

## OPS: Monitoring and alerts

| ID | Story | Acceptance criteria (test first) | Test | Phase | Pts | Status | Origin |
|---|---|---|---|---|---|---|---|
| OPS1 | As an operator, I need one JSON log line per request so problems can be searched | Each request logs level, method, path, status and duration; 5xx logs as ERROR with a separate line holding the cause | Unit | MVP | 1 | Done | new |
| OPS2 | As an operator, I need request, error and latency metrics on a dashboard so I can see health at a glance | Metric filters produce RequestCount, ErrorCount and LatencyMs; load balancer health checks are excluded | Integration | MVP | 2 | Done | new |
| OPS3 | As an operator, I need an email within minutes of a server error so I can respond | One or more errors in a minute sends an ALARM email; recovery sends an OK email; no traffic never alarms | Integration | MVP | 2 | Done | new |
| OPS4 | As an operator, I need a repeatable failure drill so I can prove alerting works | Removing only the app's DynamoDB access produces logged errors, a dashboard spike and an alarm email, while logging keeps working | Integration | MVP | 1 | Done | new |
| OPS5 | As an operator, I need Slack messages when CI or the alarm fails so problems reach the team where it talks | Every CI run posts its result per job; every alarm change (ALARM and OK) posts through a Lambda subscribed to the alert topic; the webhook is kept out of code and state | Integration | MVP | 2 | Done | new |

## Summary

- **24 stories, 45 points.** Done: 23 stories (43 points). To do: 1 story (2 points).
- **PoC** (version 1: local and EC2): proved the pipeline from data to screen.
- **MVP** (version 2: ECS): delivery, HTTPS, monitoring, alerting and infrastructure as code.

## Moved to future work

These stories from the original backlog belong to a later architecture (uploads, processing and moderation) and are not on the current board.

| Area | Original stories | What it adds |
|---|---|---|
| Phone submissions | SUB1 to SUB9 | Members upload photos from their phones through presigned S3 URLs |
| Automatic processing | PRC1, PRC3, PRC4, PRC6, PRC7 | Uploads trigger resizing, orientation fixes and records |
| Moderation | MOD1 to MOD7 | Organizers sign in and approve or reject submissions |
| Safety screening | SAF1 to SAF5 | Automatic flagging with Rekognition (stretch) |
| Separate environments | old FND5 | Dev and prod from the same code |
| Student web interface | new | Browse by theme or photographer, likes and comments |
