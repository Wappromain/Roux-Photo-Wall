#!/bin/bash
# Creates labels, milestones and one issue per user story with the GitHub CLI (gh),
# then closes the stories that are already done so the board shows completed work.
# Usage: gh auth login, then: bash scripts/create-github-issues.sh
set -euo pipefail

for l in PoC MVP epic:FND epic:DAT epic:WAL epic:OPS; do gh label create "$l" --force >/dev/null; done

REPO=$(gh repo view --json nameWithOwner -q .nameWithOwner)
for m in PoC MVP; do gh api "repos/$REPO/milestones" -f title="$m" >/dev/null 2>&1 || true; done

URL=$(gh issue create --title 'FND1: As a developer, I need a Go module with a CI workflow so every push is tested' --body "$(printf '**Epic:** FND: Foundation and delivery\n\n**Story:** As a developer, I need a Go module with a CI workflow so every push is tested\n\n**Acceptance criteria (write the test first):** On every push, go vet and go test with the race detector must pass; the run summary shows a coverage table\n\n**Test level:** CI  ·  **Points:** 2  ·  **Origin:** FND1')" --label PoC --label epic:FND --milestone PoC)
echo "FND1 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'FND2: As a developer, I need every AWS resource defined in Terraform so the stack can be rebuilt with one command' --body "$(printf '**Epic:** FND: Foundation and delivery\n\n**Story:** As a developer, I need every AWS resource defined in Terraform so the stack can be rebuilt with one command\n\n**Acceptance criteria (write the test first):** terraform apply on an empty account yields a working wall; terraform plan on the live stack shows no changes\n\n**Test level:** Integration  ·  **Points:** 3  ·  **Origin:** PW-1')" --label MVP --label epic:FND --milestone MVP)
echo "FND2 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'FND3: As a developer, I need remote Terraform state with locking so applies are safe from any machine' --body "$(printf '**Epic:** FND: Foundation and delivery\n\n**Story:** As a developer, I need remote Terraform state with locking so applies are safe from any machine\n\n**Acceptance criteria (write the test first):** State lives in a versioned, encrypted S3 backend with a lock file; a second concurrent apply waits or fails\n\n**Test level:** Integration  ·  **Points:** 2  ·  **Origin:** FND2')" --label MVP --label epic:FND --milestone MVP)
echo "FND3 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'FND4: As a developer, I need CI to run terraform fmt, validate and plan so infrastructure changes are reviewed' --body "$(printf '**Epic:** FND: Foundation and delivery\n\n**Story:** As a developer, I need CI to run terraform fmt, validate and plan so infrastructure changes are reviewed\n\n**Acceptance criteria (write the test first):** Every push runs terraform fmt and validate, and invalid HCL fails the build; a push to main shows the plan in the run summary\n\n**Test level:** CI  ·  **Points:** 2  ·  **Origin:** FND3')" --label MVP --label epic:FND --milestone MVP)
echo "FND4 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'FND5: As a developer, I need each push to main built into one container image and deployed to ECS so code ships without manual steps' --body "$(printf '**Epic:** FND: Foundation and delivery\n\n**Story:** As a developer, I need each push to main built into one container image and deployed to ECS so code ships without manual steps\n\n**Acceptance criteria (write the test first):** A push to main registers a new task definition revision and the service becomes stable on it; a failing test pushes nothing to ECR\n\n**Test level:** CI  ·  **Points:** 3  ·  **Origin:** FND4')" --label MVP --label epic:FND --milestone MVP)
echo "FND5 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'FND6: As a developer, I need CI to sign in to AWS without stored keys so a leaked secret cannot expose the account' --body "$(printf '**Epic:** FND: Foundation and delivery\n\n**Story:** As a developer, I need CI to sign in to AWS without stored keys so a leaked secret cannot expose the account\n\n**Acceptance criteria (write the test first):** GitHub Actions assumes an IAM role through OIDC, trusted only for main of this repository; the repository holds no AWS keys\n\n**Test level:** CI  ·  **Points:** 2  ·  **Origin:** new')" --label MVP --label epic:FND --milestone MVP)
echo "FND6 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'FND7: As a new contributor, I need a README with run and deploy instructions so I can run the project without asking' --body "$(printf '**Epic:** FND: Foundation and delivery\n\n**Story:** As a new contributor, I need a README with run and deploy instructions so I can run the project without asking\n\n**Acceptance criteria (write the test first):** Following the README alone, the wall runs locally and the deploy and failure drill steps work\n\n**Test level:** Manual  ·  **Points:** 1  ·  **Origin:** new')" --label MVP --label epic:FND --milestone MVP)
echo "FND7 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'DAT1: As an organizer, I need a record for each photo so it can be shown with its details' --body "$(printf '**Epic:** DAT: Photo data\n\n**Story:** As an organizer, I need a record for each photo so it can be shown with its details\n\n**Acceptance criteria (write the test first):** A record holds id, theme, photographer, location, caption and image key; the memory and DynamoDB stores pass the same tests\n\n**Test level:** Unit  ·  **Points:** 2  ·  **Origin:** PRC5')" --label PoC --label epic:DAT --milestone PoC)
echo "DAT1 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'DAT2: As an organizer, I need to add, edit and remove photos through an API so the wall updates without a redeploy' --body "$(printf '**Epic:** DAT: Photo data\n\n**Story:** As an organizer, I need to add, edit and remove photos through an API so the wall updates without a redeploy\n\n**Acceptance criteria (write the test first):** POST, PUT and DELETE /api/photos return 201, 200 and 204; bad input returns 400, a missing photo 404, a duplicate 409\n\n**Test level:** Unit  ·  **Points:** 3  ·  **Origin:** new')" --label PoC --label epic:DAT --milestone PoC)
echo "DAT2 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'DAT3: As an organizer, I need concurrent edits never to overwrite each other so captions stay correct' --body "$(printf '**Epic:** DAT: Photo data\n\n**Story:** As an organizer, I need concurrent edits never to overwrite each other so captions stay correct\n\n**Acceptance criteria (write the test first):** Creating an existing id returns 409 and updating a missing id returns 404, enforced by DynamoDB conditional writes\n\n**Test level:** Unit  ·  **Points:** 2  ·  **Origin:** new')" --label MVP --label epic:DAT --milestone MVP)
echo "DAT3 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'DAT4: As a viewer, I need photos resized to at most 1920 px so the wall loads fast on campus Wi-Fi' --body "$(printf '**Epic:** DAT: Photo data\n\n**Story:** As a viewer, I need photos resized to at most 1920 px so the wall loads fast on campus Wi-Fi\n\n**Acceptance criteria (write the test first):** Given a 4032 px original, the display copy is at most 1920 px on its long edge and the original is kept\n\n**Test level:** Unit  ·  **Points:** 2  ·  **Origin:** PRC2')" --label MVP --label epic:DAT --milestone MVP)
echo "DAT4 -> $URL"

URL=$(gh issue create --title 'WAL1: As a viewer, I need a slideshow feed so the screen knows what to show' --body "$(printf '**Epic:** WAL: Wall display\n\n**Story:** As a viewer, I need a slideshow feed so the screen knows what to show\n\n**Acceptance criteria (write the test first):** GET /api/slideshow returns the theme, an optional banner and an ordered list of slides\n\n**Test level:** Unit  ·  **Points:** 2  ·  **Origin:** WAL1')" --label PoC --label epic:WAL --milestone PoC)
echo "WAL1 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'WAL2: As a viewer, I need the month'\''s theme shown first so the wall matches the season' --body "$(printf '**Epic:** WAL: Wall display\n\n**Story:** As a viewer, I need the month'\''s theme shown first so the wall matches the season\n\n**Acceptance criteria (write the test first):** With themed photos: two themed, then one other, repeating. With none: every photo shuffled, then a coming soon card\n\n**Test level:** Unit  ·  **Points:** 2  ·  **Origin:** new')" --label PoC --label epic:WAL --milestone PoC)
echo "WAL2 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'WAL3: As a viewer, I need the wall to rotate photos full screen so it runs unattended' --body "$(printf '**Epic:** WAL: Wall display\n\n**Story:** As a viewer, I need the wall to rotate photos full screen so it runs unattended\n\n**Acceptance criteria (write the test first):** The page advances every 8 seconds with no input, full screen in a browser on the lobby desktop that drives the first floor TV\n\n**Test level:** E2E  ·  **Points:** 2  ·  **Origin:** WAL3')" --label PoC --label epic:WAL --milestone PoC)
echo "WAL3 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'WAL4: As a viewer, I need new photos to appear without a reload so the wall stays fresh' --body "$(printf '**Epic:** WAL: Wall display\n\n**Story:** As a viewer, I need new photos to appear without a reload so the wall stays fresh\n\n**Acceptance criteria (write the test first):** The page checks for photos every 5 minutes and adds new ones at the end of the current pass\n\n**Test level:** E2E  ·  **Points:** 2  ·  **Origin:** WAL4')" --label PoC --label epic:WAL --milestone PoC)
echo "WAL4 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'WAL5: As a photographer, I need my name, location and caption shown so I am recognized' --body "$(printf '**Epic:** WAL: Wall display\n\n**Story:** As a photographer, I need my name, location and caption shown so I am recognized\n\n**Acceptance criteria (write the test first):** The overlay shows the theme tag, caption, photographer and location as escaped text\n\n**Test level:** E2E  ·  **Points:** 1  ·  **Origin:** WAL5')" --label MVP --label epic:WAL --milestone MVP)
echo "WAL5 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'WAL6: As a viewer, I need the wall to keep running if the API fails so the screen never goes blank' --body "$(printf '**Epic:** WAL: Wall display\n\n**Story:** As a viewer, I need the wall to keep running if the API fails so the screen never goes blank\n\n**Acceptance criteria (write the test first):** On a failed check the open wall keeps rotating; a fresh visitor sees a short break message\n\n**Test level:** E2E  ·  **Points:** 1  ·  **Origin:** WAL6')" --label MVP --label epic:WAL --milestone MVP)
echo "WAL6 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'WAL7: As a viewer, I need the wall served over HTTPS from healthy servers so the lobby browser can trust it' --body "$(printf '**Epic:** WAL: Wall display\n\n**Story:** As a viewer, I need the wall served over HTTPS from healthy servers so the lobby browser can trust it\n\n**Acceptance criteria (write the test first):** The load balancer serves HTTPS and only sends traffic to tasks passing /healthz; a failed task is replaced\n\n**Test level:** Integration  ·  **Points:** 2  ·  **Origin:** new')" --label MVP --label epic:WAL --milestone MVP)
echo "WAL7 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'WAL8: As a viewer, I need photos served without the bucket being writable or listable so they stay safe' --body "$(printf '**Epic:** WAL: Wall display\n\n**Story:** As a viewer, I need photos served without the bucket being writable or listable so they stay safe\n\n**Acceptance criteria (write the test first):** Only objects under photos/ are publicly readable; listing, upload and delete are refused\n\n**Test level:** Integration  ·  **Points:** 1  ·  **Origin:** WAL2')" --label PoC --label epic:WAL --milestone PoC)
echo "WAL8 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'OPS1: As an operator, I need one JSON log line per request so problems can be searched' --body "$(printf '**Epic:** OPS: Monitoring and alerts\n\n**Story:** As an operator, I need one JSON log line per request so problems can be searched\n\n**Acceptance criteria (write the test first):** Each request logs level, method, path, status and duration; 5xx logs as ERROR with a separate line holding the cause\n\n**Test level:** Unit  ·  **Points:** 1  ·  **Origin:** new')" --label MVP --label epic:OPS --milestone MVP)
echo "OPS1 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'OPS2: As an operator, I need request, error and latency metrics on a dashboard so I can see health at a glance' --body "$(printf '**Epic:** OPS: Monitoring and alerts\n\n**Story:** As an operator, I need request, error and latency metrics on a dashboard so I can see health at a glance\n\n**Acceptance criteria (write the test first):** Metric filters produce RequestCount, ErrorCount and LatencyMs; load balancer health checks are excluded\n\n**Test level:** Integration  ·  **Points:** 2  ·  **Origin:** new')" --label MVP --label epic:OPS --milestone MVP)
echo "OPS2 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'OPS3: As an operator, I need an email within minutes of a server error so I can respond' --body "$(printf '**Epic:** OPS: Monitoring and alerts\n\n**Story:** As an operator, I need an email within minutes of a server error so I can respond\n\n**Acceptance criteria (write the test first):** One or more errors in a minute sends an ALARM email; recovery sends an OK email; no traffic never alarms\n\n**Test level:** Integration  ·  **Points:** 2  ·  **Origin:** new')" --label MVP --label epic:OPS --milestone MVP)
echo "OPS3 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'OPS4: As an operator, I need a repeatable failure drill so I can prove alerting works' --body "$(printf '**Epic:** OPS: Monitoring and alerts\n\n**Story:** As an operator, I need a repeatable failure drill so I can prove alerting works\n\n**Acceptance criteria (write the test first):** Removing only the app'\''s DynamoDB access produces logged errors, a dashboard spike and an alarm email, while logging keeps working\n\n**Test level:** Integration  ·  **Points:** 1  ·  **Origin:** new')" --label MVP --label epic:OPS --milestone MVP)
echo "OPS4 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

URL=$(gh issue create --title 'OPS5: As an operator, I need Slack messages when CI or the alarm fails so problems reach the team where it talks' --body "$(printf '**Epic:** OPS: Monitoring and alerts\n\n**Story:** As an operator, I need Slack messages when CI or the alarm fails so problems reach the team where it talks\n\n**Acceptance criteria (write the test first):** Every CI run posts its result per job; every alarm change (ALARM and OK) posts through a Lambda subscribed to the alert topic; the webhook is kept out of code and state\n\n**Test level:** Integration  ·  **Points:** 2  ·  **Origin:** new')" --label MVP --label epic:OPS --milestone MVP)
echo "OPS5 -> $URL"
gh issue close "$URL" --reason completed >/dev/null

echo "Done. Add the issues to your Project board: Projects > your board > Add item > select all."
