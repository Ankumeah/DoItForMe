package main

import (
	"log"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/socketmode"

	"github.com/Ankumeah/DoItForMe/state"
)

func GetConn() {
	state.Conn.Api = slack.New(
		state.Env.SlackBotToken,
		slack.OptionAppLevelToken(state.Env.SlackAppToken),
	)
	state.Conn.Client = socketmode.New(state.Conn.Api)

	auth, err := state.Conn.Api.AuthTest()
	if err != nil {
		log.Fatalf("Error in slack api auth: %v\n", err)
	}

	state.BotMention = "<@" + auth.UserID + ">"
}
