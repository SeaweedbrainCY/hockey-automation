package configuration

import (
	"log"
	"os"
	"strconv"
)

type Conf struct {
	NHLGameStartWebhookURL     string
	NHLGoalWebhookURL          string
	ShoutrrrNotificationURL    string
	NHLTeamAbbrName            string
	NHLCheckIntervalTimeSecond int
}

func LoadConf() Conf {
	nhlGameStartWebhookURL := os.Getenv("NHL_GAME_START_WEBHOOK_URL")
	if nhlGameStartWebhookURL == "" {
		nhlGameStartWebhookURL = os.Getenv("GAME_START_WEBHOOK_URL")
		if nhlGameStartWebhookURL == "" {
			log.Fatal("NHL_GAME_START_WEBHOOK_URL is empty.")
		}
		log.Println("WARNING. GAME_START_WEBHOOK_URL is deprecated. You should use NHL_GAME_START_WEBHOOK_URL.")
	}

	nhlGoalWebhookURL := os.Getenv("NHL_GOAL_WEBHOOK_URL")
	if nhlGoalWebhookURL == "" {
		nhlGoalWebhookURL = os.Getenv("GOAL_WEBHOOK_URL")
		if nhlGoalWebhookURL == "" {
			log.Fatal("NHL_GOAL_WEBHOOK_URL is empty.")
		}
		log.Println("WARNING. GOAL_WEBHOOK_URL is deprecated. You should use NHL_GOAL_WEBHOOK_URL.")
	}

	shoutrrrURL := os.Getenv("SHOUTRRR_NOTIFICATION_URL")
	if shoutrrrURL == "" {
		log.Fatal("SHOUTRRR_NOTIFICATION_URL is empty.")
	}

	nhlTeamAbbrName := os.Getenv("NHL_TEAM_ABBR_NAME")
	if nhlTeamAbbrName == "" {
		nhlTeamAbbrName = os.Getenv("TEAM_ABBR_NAME")
		if nhlTeamAbbrName == "" {
			log.Fatal("NHL_TEAM_ABBR_NAME is empty.")
		}
		log.Println("WARNING. TEAM_ABBR_NAME is deprecated. You should use NHL_TEAM_ABBR_NAME.")
	}

	nhlCheckIntervalTimeSecond := 5
	nhlCheckIntervalTimeSecondStr := os.Getenv("NHL_CHECK_INTERVAL_TIME_SECOND")
	if nhlCheckIntervalTimeSecondStr == "" {
		nhlCheckIntervalTimeSecondStr = os.Getenv("CHECK_INTERVAL_TIME_SECOND")
		if nhlCheckIntervalTimeSecondStr != "" {
			log.Println("WARNING. CHECK_INTERVAL_TIME_SECOND is deprecated. You should use NHL_CHECK_INTERVAL_TIME_SECOND.")
		}
	}
	if nhlCheckIntervalTimeSecondStr != "" {
		number, err := strconv.Atoi(nhlCheckIntervalTimeSecondStr)
		if err == nil {
			nhlCheckIntervalTimeSecond = number
		}
	} else {
		log.Println("NHL_CHECK_INTERVAL_TIME_SECOND not set, defaulting to 5s.")
	}

	return Conf{
		NHLGameStartWebhookURL:     nhlGameStartWebhookURL,
		NHLGoalWebhookURL:          nhlGoalWebhookURL,
		ShoutrrrNotificationURL:    shoutrrrURL,
		NHLTeamAbbrName:            nhlTeamAbbrName,
		NHLCheckIntervalTimeSecond: nhlCheckIntervalTimeSecond,
	}
}
