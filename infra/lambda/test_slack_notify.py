"""Unit tests for the Slack formatter. Run: python -m unittest discover infra/lambda"""
import os
import sys
import types
import unittest

sys.modules.setdefault("boto3", types.ModuleType("boto3"))  # not needed for formatting
sys.path.insert(0, os.path.dirname(__file__))
import slack_notify  # noqa: E402


class FormatAlarmTest(unittest.TestCase):
    def test_alarm_message_has_icon_state_and_name(self):
        text = slack_notify.format_alarm({"NewStateValue": "ALARM", "AlarmName": "roux-wall-errors",
                                          "NewStateReason": "1 datapoint >= 1", "StateChangeTime": "t"})
        self.assertIn(":rotating_light:", text)
        self.assertIn("*ALARM*: roux-wall-errors", text)
        self.assertIn("1 datapoint >= 1", text)

    def test_ok_message_uses_check_mark(self):
        text = slack_notify.format_alarm({"NewStateValue": "OK", "AlarmName": "roux-wall-errors"})
        self.assertIn(":white_check_mark:", text)

    def test_dashboard_link_added_when_configured(self):
        os.environ["DASHBOARD_URL"] = "https://example.com/dash"
        try:
            text = slack_notify.format_alarm({"NewStateValue": "OK", "AlarmName": "a"})
        finally:
            del os.environ["DASHBOARD_URL"]
        self.assertIn("<https://example.com/dash|Open the dashboard>", text)


if __name__ == "__main__":
    unittest.main()
