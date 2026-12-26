package state

// b-bUt GoLBaLs baD!!@ sybau

import (
	"github.com/slack-go/slack"
	"github.com/slack-go/slack/socketmode"
)

const CmdEndToken = "EOC"

var BotMention = ""

var Env = struct {
	SlackBotToken string `env:"SLACK_BOT_TOKEN"`
	SlackAppToken string `env:"SLACK_APP_TOKEN"`
}{}

var Conn = struct {
	Api    *slack.Client
	Client *socketmode.Client
}{}
