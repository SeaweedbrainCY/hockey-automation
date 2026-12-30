package configuration

import "testing"

func TestLoadConfWithCurrentVars(t *testing.T) {
	t.Setenv("TEAM_ABBR_NAME", "")
	t.Setenv("CHECK_INTERVAL_TIME_SECOND", "")
	t.Setenv("GAME_START_WEBHOOK_URL", "")
	t.Setenv("GOAL_WEBHOOK_URL", "")

	t.Setenv("NHL_TEAM_ABBR_NAME", "MTL")
	t.Setenv("NHL_CHECK_INTERVAL_TIME_SECOND", "10")
	t.Setenv("NHL_GAME_START_WEBHOOK_URL", "http://ha.local/start")
	t.Setenv("NHL_GOAL_WEBHOOK_URL", "http://ha.local/goal")
	t.Setenv("SHOUTRRR_NOTIFICATION_URL", "discord://token@id")

	want := Conf{
		NHLGameStartWebhookURL:     "http://ha.local/start",
		NHLGoalWebhookURL:          "http://ha.local/goal",
		ShoutrrrNotificationURL:    "discord://token@id",
		NHLTeamAbbrName:            "MTL",
		NHLCheckIntervalTimeSecond: 10,
	}
	if got := LoadConf(); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestLoadConfWithDeprecatedVars(t *testing.T) {
	t.Setenv("NHL_TEAM_ABBR_NAME", "")
	t.Setenv("NHL_CHECK_INTERVAL_TIME_SECOND", "")
	t.Setenv("NHL_GAME_START_WEBHOOK_URL", "")
	t.Setenv("NHL_GOAL_WEBHOOK_URL", "")

	t.Setenv("TEAM_ABBR_NAME", "MTL")
	t.Setenv("CHECK_INTERVAL_TIME_SECOND", "10")
	t.Setenv("GAME_START_WEBHOOK_URL", "http://ha.local/start")
	t.Setenv("GOAL_WEBHOOK_URL", "http://ha.local/goal")
	t.Setenv("SHOUTRRR_NOTIFICATION_URL", "discord://token@id")

	want := Conf{
		NHLGameStartWebhookURL:     "http://ha.local/start",
		NHLGoalWebhookURL:          "http://ha.local/goal",
		ShoutrrrNotificationURL:    "discord://token@id",
		NHLTeamAbbrName:            "MTL",
		NHLCheckIntervalTimeSecond: 10,
	}
	if got := LoadConf(); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
