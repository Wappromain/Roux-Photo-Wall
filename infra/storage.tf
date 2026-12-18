# Photo files, photo metadata and container images.

# ---------- S3: photo files ----------
resource "aws_s3_bucket" "photos" {
  bucket = var.photo_bucket_name

  lifecycle {
    prevent_destroy = true # holds member photos
  }
}

# Public policies are allowed (for photos/ only); ACLs stay blocked.
resource "aws_s3_bucket_public_access_block" "photos" {
  bucket                  = aws_s3_bucket.photos.id
  block_public_acls       = true
  ignore_public_acls      = true
  block_public_policy     = false
  restrict_public_buckets = false
}

resource "aws_s3_bucket_policy" "photos" {
  bucket = aws_s3_bucket.photos.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Sid       = "PublicReadPhotos"
      Effect    = "Allow"
      Principal = "*"
      Action    = "s3:GetObject"
      Resource  = "${aws_s3_bucket.photos.arn}/photos/*"
    }]
  })

  depends_on = [aws_s3_bucket_public_access_block.photos]
}

# ---------- DynamoDB: photo metadata ----------
resource "aws_dynamodb_table" "photos" {
  name         = var.table_name
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "id"

  attribute {
    name = "id"
    type = "S"
  }

  lifecycle {
    prevent_destroy = true # holds every caption
  }
}

# ---------- ECR: container images ----------
resource "aws_ecr_repository" "app" {
  name                 = var.name
  image_tag_mutability = "MUTABLE" # CI moves the latest tag on every push

  image_scanning_configuration {
    scan_on_push = true
  }
}

# CI pushes one image per commit; keep the 10 most recent.
resource "aws_ecr_lifecycle_policy" "app" {
  repository = aws_ecr_repository.app.name
  policy = jsonencode({
    rules = [{
      rulePriority = 1
      description  = "Keep the 10 most recent images"
      selection = {
        tagStatus   = "any"
        countType   = "imageCountMoreThan"
        countNumber = 10
      }
      action = { type = "expire" }
    }]
  })
}
