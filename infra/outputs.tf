output "wall_url" {
  description = "Public HTTPS address of the wall"
  value       = try(aws_ecs_express_gateway_service.wall.ingress_paths[0].endpoint, null)
}

output "service_arn" {
  value = aws_ecs_express_gateway_service.wall.service_arn
}

output "ecr_repository_url" {
  value = aws_ecr_repository.app.repository_url
}

output "photo_bucket" {
  value = aws_s3_bucket.photos.bucket
}

output "github_actions_role_arn" {
  value = aws_iam_role.github.arn
}
