"""Posts CloudWatch alarm notifications from SNS to Slack.

The Slack webhook URL is read once per cold start from an SSM SecureString parameter,
so it never appears in code, Terraform state or environment variables.
"""
import json
import os
import urllib.request

import boto3

_webhook = None


def webhook_url():
    global _webhook
    if _webhook is None:
        ssm = boto3.client("ssm")
        param = ssm.get_parameter(Name=os.environ["WEBHOOK_PARAM"], WithDecryption=True)
        _webhook = param["Parameter"]["Value"]
    return _webhook


def format_alarm(message: dict) -> str:
    """Turns a CloudWatch alarm notification into one Slack message."""
    state = message.get("NewStateValue", "UNKNOWN")
    icon = {"ALARM": ":rotating_light:", "OK": ":white_check_mark:"}.get(state, ":grey_question:")
    name = message.get("AlarmName", "unknown alarm")
    reason = message.get("NewStateReason", "")
    when = message.get("StateChangeTime", "")
    dashboard = os.environ.get("DASHBOARD_URL", "")
    lines = [f"{icon} *{state}*: {name}", reason, when]
    if dashboard:
        lines.append(f"<{dashboard}|Open the dashboard>")
    return "\n".join(line for line in lines if line)


def post(text: str) -> None:
    body = json.dumps({"text": text}).encode()
    req = urllib.request.Request(webhook_url(), data=body, headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=10) as resp:
        resp.read()


def handler(event, context):
    for record in event.get("Records", []):
        raw = record["Sns"]["Message"]
        try:
            text = format_alarm(json.loads(raw))
        except (ValueError, TypeError):
            text = raw  # not an alarm (for example a manual test message): pass it through
        post(text)
    return {"posted": len(event.get("Records", []))}
