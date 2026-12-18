# Roux Photo Wall: Project Plan

This plan captures the scope, requirements and path to the product for the Roux Photo Wall. It was written before the build as a test first backlog and is kept here in its updated form, adapted to the architecture that was actually built. User stories with acceptance criteria are in [user-stories.md](user-stories.md), and the architecture diagram is [architecture.png](architecture.png).

## Pitch

Roux Photo Wall turns the photos our community takes into a living display in the Roux lobby. Photos from the Roux Photography Club rotate on the lobby screen, each credited to its photographer, organized around a monthly theme. The whole system runs on AWS, is tested and deployed on every push, and alerts its owner within minutes when something breaks.

**One sentence version:** the club's best shots, on the Roux wall, credited to the students who took them.

## Epic

> As a member of the Roux community, I want photos from the Roux Photography Club rotating on a lobby screen, each credited to its photographer, so our work has an audience on campus.

The epic is split into four groups of user stories:

| Group | What it covers |
|---|---|
| FND: Foundation and delivery | CI, container builds, deployment, infrastructure as code |
| DAT: Photo data | Photo records, the REST API, safe concurrent edits, image sizing |
| WAL: Wall display | The slideshow, theme ordering, captions, resilience, HTTPS |
| OPS: Monitoring and alerts | Structured logs, metrics, dashboard, alarm, Slack, failure drill |

## Objectives and key results

**Objective 1: give club photos a reliable audience on campus.**
- KR1: the wall runs unattended on the lobby screen, rotating photos with no input.
- KR2: the wall is served over HTTPS, and only healthy servers receive traffic.
- KR3: a backend failure never leaves the screen blank.

**Objective 2: make the wall cheap and safe to run.**
- KR1: a server error reaches the owner within five minutes. *Measured in the failure drill: about two minutes.*
- KR2: a push to main is live within ten minutes, with no manual steps. *Measured: about five minutes.*
- KR3: no access keys are stored anywhere in the system.
- KR4: the whole stack can be rebuilt from code with one command (Terraform).

## Scope: proof of concept and MVP

| Phase | Goal | Built as |
|---|---|---|
| **Proof of concept** | Prove the path from photo data to a screen | Version 1: the Go app locally, then Docker on one EC2 server, with DynamoDB and S3 |
| **MVP** | Make it reliable, observable and repeatable | Version 2: ECS Express Mode behind HTTPS, CI/CD to ECR and ECS, CloudWatch monitoring and alarms, Terraform |

**Out of scope for this term**, moved to future work: phone submissions, automatic processing, organizer moderation, safety screening, separate dev and prod environments, and the student web interface.

## Architecture and alternatives

The current architecture is shown in [architecture.png](architecture.png). The main decisions and their alternatives:

| Decision | Chosen | Alternatives considered | Why |
|---|---|---|---|
| Hosting | ECS Fargate through Express Mode | Single EC2 server (version 1), App Runner, Lambda | No servers to manage, health checked and self healing, HTTPS included. App Runner closed to new customers in April 2026. EC2 was the proof of concept and was replaced on the professor's recommendation. |
| Photo metadata | DynamoDB, on demand | One JSON file in S3, SQLite on the server, RDS Postgres | Near zero cost at school scale, conditional writes prevent lost edits, new fields need no migration. A JSON file loses edits; SQLite ties data to one machine; RDS is an always on server. |
| Photo files | S3, public read on photos/ only | Serving files from the app server, CloudFront | Cheap and durable; large files never pass through the app. CloudFront is the planned upgrade. |
| Monitoring | CloudWatch logs, metric filters, dashboard and alarm | Third party monitoring | Built into AWS, fed directly by the app's JSON logs, fits the free plan. |
| CI/CD access to AWS | GitHub OIDC with a narrowly scoped IAM role | Access keys stored as repository secrets | No long lived secret to leak; trusted only for main of this repository. |
| Infrastructure | Terraform | AWS CLI scripts, CloudFormation | Required by the course; reproducible, reviewable in pull requests, and supports ECS Express Mode. |
| Alarm alerts to Slack | Small Python Lambda subscribed to the alert topic | AWS Chatbot (Amazon Q Developer in chat apps), email only | One webhook shared with CI, readable message format, unit tested, and the webhook stays in SSM rather than code or state. Email remains as a second channel. |

## Build order

Each step is a vertical slice that ends with something demonstrable, built test first: write a failing test, make it pass, commit.

**Proof of concept**
1. Photo model and Store interface (DAT1)
2. Slideshow ordering with theme fallback (WAL1, WAL2)
3. REST API (DAT2)
4. Slideshow page and request logging (WAL3, WAL4, OPS1)
5. Docker image and CI (FND1)
6. DynamoDB and S3 behind the same interface (DAT1, WAL8)
7. Deploy to EC2 with CloudWatch logs. *Demo: the wall runs on AWS.*

**MVP**
8. Metrics, dashboard, alarm and failure drill (OPS2 to OPS4)
9. Graceful failure handling and DynamoDB conditional writes (WAL6, DAT3)
10. Move to ECS Express Mode with HTTPS (WAL7)
11. CI/CD: images pushed to ECR with OIDC and deployed on every push (FND5, FND6)
12. README and documentation (FND7)
13. Terraform for every resource, with remote state and plan in CI (FND2 to FND4). *Done: 24 existing resources imported, then `terraform plan` showed no changes.*
14. Slack alerts for CI and the alarm, through a Lambda on the alert topic (OPS5). *Demo: the full MVP.*
15. Display sized photos (DAT4). *Still to do: the one open story.*

**Status:** 23 of 24 stories done (43 of 45 points). Steps 1 to 14 are complete.

## Decisions

- **Display:** a TV in the first floor lobby, driven by a lobby desktop running a browser in full screen (WAL3).
- **Photos for the pilot:** supplied by the club, so submissions are not needed this term.
- **Themes:** one theme per month; when a theme has no photos yet, the wall falls back to all photos and shows a coming soon card (WAL2).

## Changes from the original plan

The original plan was a serverless upload pipeline: presigned uploads, Lambda processing, Cognito moderation and CloudFront. During the term the scope was narrowed to club supplied photos so the core wall, its delivery pipeline and its monitoring could be finished to a high standard. The upload, processing and moderation stories remain in the backlog as future work, and the current architecture (a stateless container, DynamoDB and S3) supports adding them without a rebuild.
