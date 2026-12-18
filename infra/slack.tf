# Sends every alarm notification (ALARM and OK) to Slack through a small Python Lambda
# subscribed to the alerts topic. The webhook URL lives in an SSM SecureString parameter
# created by hand (see infra/README.md), so it never appears in code or Terraform state.

variable "slack_webhook_param" {
  description = "Name of the SSM SecureString parameter holding the Slack webhook URL"
  type        = string
  default     = "/roux-photo-wall/slack-webhook"
}

data "archive_file" "slack" {
  type        = "zip"
  source_file = "${path.module}/lambda/slack_notify.py"
  output_path = "${path.module}/.build/slack_notify.zip"
}

resource "aws_iam_role" "slack" {
  name = "roux-wall-slack-notifier"
  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Principal = { Service = "lambda.amazonaws.com" }
      Action    = "sts:AssumeRole"
    }]
  })
}

resource "aws_iam_role_policy_attachment" "slack_logs" {
  role       = aws_iam_role.slack.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

resource "aws_iam_role_policy" "slack_webhook" {
  name = "read-slack-webhook"
  role = aws_iam_role.slack.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect   = "Allow"
      Action   = "ssm:GetParameter"
      Resource = "arn:aws:ssm:${var.region}:${local.account_id}:parameter${var.slack_webhook_param}"
    }]
  })
}

resource "aws_cloudwatch_log_group" "slack" {
  name              = "/aws/lambda/roux-wall-slack"
  retention_in_days = 14
}

resource "aws_lambda_function" "slack" {
  function_name    = "roux-wall-slack"
  role             = aws_iam_role.slack.arn
  runtime          = "python3.12"
  handler          = "slack_notify.handler"
  filename         = data.archive_file.slack.output_path
  source_code_hash = data.archive_file.slack.output_base64sha256
  timeout          = 15

  environment {
    variables = {
      WEBHOOK_PARAM = var.slack_webhook_param
      DASHBOARD_URL = "https://${var.region}.console.aws.amazon.com/cloudwatch/home?region=${var.region}#dashboards/dashboard/RouxPhotoWall"
    }
  }

  depends_on = [aws_cloudwatch_log_group.slack, aws_iam_role_policy_attachment.slack_logs]
}

resource "aws_lambda_permission" "sns" {
  statement_id  = "AllowAlertsTopic"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.slack.function_name
  principal     = "sns.amazonaws.com"
  source_arn    = aws_sns_topic.alerts.arn
}

resource "aws_sns_topic_subscription" "slack" {
  topic_arn = aws_sns_topic.alerts.arn
  protocol  = "lambda"
  endpoint  = aws_lambda_function.slack.arn

  depends_on = [aws_lambda_permission.sns]
}
