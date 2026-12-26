package main

import (
	"log"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/socketmode"
)

func GetConn() {
	Conn.Api = slack.New(
		Env.SlackBotToken,
		slack.OptionAppLevelToken(Env.SlackAppToken),
	)
	Conn.Client = socketmode.New(Conn.Api)

	auth, err := Conn.Api.AuthTest()
	if err != nil {
		log.Fatalf("Error in slack api auth: %v\n", err)
	}

	BotMention = "<@" + auth.UserID + ">"
}
