# Infrastructure (Terraform)

Every AWS resource for the Roux Photo Wall is defined here.

| File | What it defines |
|---|---|
| `versions.tf` | Terraform and AWS provider versions, S3 remote state with locking |
| `storage.tf` | S3 photo bucket and policy, DynamoDB table, ECR repository and image cleanup rule |
| `iam.tf` | Task, execution and infrastructure roles for ECS; GitHub OIDC provider and CI role |
| `ecs.tf` | The ECS Express Mode service (load balancer, HTTPS, scaling) |
| `monitoring.tf` | Log group, metric filters, dashboard, SNS topic and email, error alarm |
| `imports.tf` | One time adoption of resources first created with the AWS CLI |
| `bootstrap/` | The S3 bucket that stores Terraform state (applied once, separately) |

**Who owns what:** Terraform owns the infrastructure. CI owns rollouts: every push to main registers a new task definition revision from `deploy/task-definition.json` and points the service at it, so Terraform ignores the service's container settings after creation.

## Requirements

- Terraform 1.10 or newer (Windows: `winget install Hashicorp.Terraform`, then reopen Git Bash)
- AWS CLI signed in: `aws login`
- In Git Bash: `export MSYS_NO_PATHCONV=1`

## First time setup

**1. Create the state bucket** (once):

```bash
cd infra/bootstrap
terraform init
terraform apply
```

**2. Adopt the existing email subscription.** Find its ARN:

```bash
aws sns list-subscriptions-by-topic --topic-arn arn:aws:sns:us-east-2:078852545386:roux-wall-alerts \
  --query "Subscriptions[0].SubscriptionArn" --output text
```

Paste it into the commented `aws_sns_topic_subscription.email` block in `imports.tf` and uncomment the block. (Skipping this creates a second subscription and a new confirmation email.)

**3. Plan and review:**

```bash
cd infra
terraform init
terraform plan -out tfplan
```

Expect roughly: **24 to import**, **3 to add** (the ECR cleanup rule and the two CI permissions for running `terraform plan`), and some **in place updates** that only add the `Project` and `ManagedBy` tags. Nothing should be **destroyed** or **replaced**; if the plan shows either, stop and check before applying.

**4. Apply:**

```bash
terraform apply tfplan
terraform output wall_url
```

After a successful apply the import blocks have done their job and `imports.tf` can be deleted.

## Everyday use

| Task | Command |
|---|---|
| Preview a change | `terraform plan` |
| Apply a change | `terraform apply` |
| Pause the wall (removes the load balancer and tasks, keeps data) | `terraform destroy -target=aws_ecs_express_gateway_service.wall` |
| Bring the wall back (new URL) | `terraform apply`, then `terraform output wall_url` |

The photo bucket, DynamoDB table and state bucket have `prevent_destroy`, so Terraform refuses to delete them by accident.

## Rebuilding from an empty account

Delete `imports.tf`, apply `bootstrap/`, then apply this folder. Build and push an image (push to main), and CI deploys it. The OIDC subject in `variables.tf` and the bucket name must match the new repository and account.
