# Logs, metrics, dashboard and the email alarm. Everything is built from the app's JSON logs.

resource "aws_cloudwatch_log_group" "app" {
  name              = "/${var.name}"
  retention_in_days = 14
}

locals {
  namespace = "RouxPhotoWall"
  # Real visitor requests only: load balancer health checks are excluded.
  visitor_requests = "{ $.msg = \"request\" && $.path != \"/healthz\" }"
}

resource "aws_cloudwatch_log_metric_filter" "errors" {
  name           = "errors"
  log_group_name = aws_cloudwatch_log_group.app.name
  pattern        = "{ $.level = \"ERROR\" }"

  metric_transformation {
    name          = "ErrorCount"
    namespace     = local.namespace
    value         = "1"
    default_value = "0"
  }
}

resource "aws_cloudwatch_log_metric_filter" "requests" {
  name           = "requests"
  log_group_name = aws_cloudwatch_log_group.app.name
  pattern        = local.visitor_requests

  metric_transformation {
    name          = "RequestCount"
    namespace     = local.namespace
    value         = "1"
    default_value = "0"
  }
}

resource "aws_cloudwatch_log_metric_filter" "latency" {
  name           = "latency"
  log_group_name = aws_cloudwatch_log_group.app.name
  pattern        = local.visitor_requests

  metric_transformation {
    name      = "LatencyMs"
    namespace = local.namespace
    value     = "$.duration_ms"
  }
}

resource "aws_cloudwatch_dashboard" "main" {
  dashboard_name = "RouxPhotoWall"
  dashboard_body = file("${path.module}/../deploy/dashboard.json")
}

# ---------- Alerting ----------
resource "aws_sns_topic" "alerts" {
  name = "roux-wall-alerts"
}

# Email subscriptions must be confirmed from the inbox once.
resource "aws_sns_topic_subscription" "email" {
  topic_arn = aws_sns_topic.alerts.arn
  protocol  = "email"
  endpoint  = var.alert_email
}

resource "aws_cloudwatch_metric_alarm" "errors" {
  alarm_name          = "roux-wall-errors"
  alarm_description   = "Roux Photo Wall returned a 5xx error"
  namespace           = local.namespace
  metric_name         = "ErrorCount"
  statistic           = "Sum"
  period              = 60
  evaluation_periods  = 1
  threshold           = 1
  comparison_operator = "GreaterThanOrEqualToThreshold"
  treat_missing_data  = "notBreaching" # no traffic is never an alarm
  alarm_actions       = [aws_sns_topic.alerts.arn]
  ok_actions          = [aws_sns_topic.alerts.arn]
}
