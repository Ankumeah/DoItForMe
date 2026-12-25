package main

import (
	"github.com/slack-go/slack"
	"github.com/slack-go/slack/socketmode"
)

func GetConn() {
	Conn.Api = slack.New(
		Env.SlackBotToken,
		slack.OptionAppLevelToken(Env.SlackAppToken),
	)
	Conn.Client = socketmode.New(Conn.Api)
}
