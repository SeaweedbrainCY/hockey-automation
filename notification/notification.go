package notification

import (
	"context"
	"log"

	"codeberg.org/seaweedbrain/hockey-automation/configuration"
	"github.com/nicholas-fedor/shoutrrr"
	"github.com/nicholas-fedor/shoutrrr/pkg/types"
)

func NotifyError(errorTitle, errorMessage string, conf configuration.Conf) {

	params := types.Params{}
	params.SetTitle(errorTitle)
	params.SetLevel(types.Error)
	if err := shoutrrr.SendContext(context.Background(), conf.ShoutrrrNotificationURL, errorMessage, &params); err != nil {
		log.Println("Error while sending notification:", err)
		return
	}
	log.Println("Successfully pushed error notification.")
}
