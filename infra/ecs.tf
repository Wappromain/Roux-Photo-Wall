# The wall itself: an ECS Express Mode service. Express Mode creates the cluster, load balancer,
# security groups, HTTPS endpoint and auto scaling on our behalf.

resource "aws_ecs_express_gateway_service" "wall" {
  service_name            = var.name
  cluster                 = "default"
  execution_role_arn      = aws_iam_role.ecs_execution.arn
  infrastructure_role_arn = aws_iam_role.ecs_infra.arn
  task_role_arn           = aws_iam_role.ecs_task.arn
  cpu                     = var.task_cpu
  memory                  = var.task_memory
  cpu_architecture        = "X86_64"
  health_check_path       = "/healthz"
  wait_for_steady_state   = true

  primary_container {
    image          = "${aws_ecr_repository.app.repository_url}:latest"
    container_port = 8080

    aws_logs_configuration {
      log_group         = aws_cloudwatch_log_group.app.name
      log_stream_prefix = "ecs"
    }

    environment {
      name  = "STORE"
      value = "dynamo"
    }
    environment {
      name  = "AWS_REGION"
      value = var.region
    }
    environment {
      name  = "DYNAMO_TABLE"
      value = aws_dynamodb_table.photos.name
    }
    environment {
      name  = "IMAGE_BASE_URL"
      value = "https://${aws_s3_bucket.photos.bucket_regional_domain_name}"
    }
  }

  scaling_target {
    min_task_count            = var.min_tasks
    max_task_count            = var.max_tasks
    auto_scaling_metric       = "AVERAGE_CPU"
    auto_scaling_target_value = 60
  }

  # Terraform owns the infrastructure; CI owns rollouts. Each push to main registers a new
  # task definition revision (from deploy/task-definition.json, image tagged with the commit)
  # and points the service at it, so the container settings below are ignored after creation.
  lifecycle {
    ignore_changes = [primary_container, cpu, memory, cpu_architecture, execution_role_arn, task_role_arn]
  }

  depends_on = [
    aws_iam_role_policy_attachment.ecs_execution,
    aws_iam_role_policy_attachment.ecs_infra,
    aws_iam_role_policy.ecs_task_dynamo,
  ]
}
