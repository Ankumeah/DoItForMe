package main

import (
	"fmt"
	"log"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"
	"github.com/slack-go/slack/socketmode"
)

func HandleMessages() {
	for e := range Conn.Client.Events {
		switch e.Type {
		case socketmode.EventTypeEventsAPI:
			payload, ok := e.Data.(slackevents.EventsAPIEvent)
			if !ok {
				continue
			}

			Conn.Client.Ack(*e.Request)

			if payload.Type != slackevents.CallbackEvent {
				continue
			}

			switch e := payload.InnerEvent.Data.(type) {
			case *slackevents.AppMentionEvent:
				HandleMention(e)
			}
		}
	}
}

// TODO: Do something useful
func HandleMention(e *slackevents.AppMentionEvent) {
	_, _, err := Conn.Api.PostMessage(
		e.Channel,
		slack.MsgOptionText(
			fmt.Sprintf("Hi <@%s>!", e.User),
			false,
		),
	)
	if err != nil {
		log.Printf("post message: %v", err)
	}
}
