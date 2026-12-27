package state

// Is this a horrible way to manage state?
// Yes
// Do I care?
// No

import (
	"net/http"
	"time"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/socketmode"
)

const CmdEndToken = "EOC"

var BotMention = ""

var Env = struct {
	SlackBotToken string `env:"SLACK_BOT_TOKEN"`
	SlackAppToken string `env:"SLACK_APP_TOKEN"`
	AIToken       string `env:"AI_TOKEN"`
	ExecWhitelist string `env:"EXEC_WHITELIST" default:""`
}{}

var Conn = struct {
	Api    *slack.Client
	Client *socketmode.Client
}{}

var HTTPClient = http.Client{Timeout: time.Minute * 1}
