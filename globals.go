package main

// b-bUt GoLBaLs baD!!@ sybau

import (
	"github.com/slack-go/slack"
	"github.com/slack-go/slack/socketmode"
)

var Env = struct {
	SlackBotToken string
	SlackAppToken string
}{}

var Conn = struct {
	Api    *slack.Client
	Client *socketmode.Client
}{}
