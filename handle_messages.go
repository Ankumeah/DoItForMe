package main

import (
	"fmt"
	"log"
	"strings"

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

func HandleMention(e *slackevents.AppMentionEvent) {
	fmt.Println(e.Text)
	if err := parseMention(e).Handle(); err != nil {
		log.Printf("Error haandling mention: %v\n", err)
	}
}

func parseMention(e *slackevents.AppMentionEvent) Cmd {
	i := strings.Index(e.Text, BotMention)
	if i < 0 {
		log.Println("BotMention not in mentined message. Bot is probably incorrectly set up")
		return &ErrCmd{e, "BotMention not in mentined message. Bot is probably incorrectly set up"}
	}

	i += len(BotMention)
	if i >= len(e.Text) {
		return &ErrCmd{e, "Empty mention"}
	}

	end := len(e.Text)
	if foundEnd := strings.Index(e.Text, CmdEndToken); foundEnd >= 0 {
		if foundEnd > i {
			end = foundEnd
		}
	}

	cmdOpts := strings.Fields(e.Text[i:end])
	cmdFunc, ok := Commands[cmdOpts[0]]
	if !ok {
		cmdFunc = func() Cmd { return &ErrCmd{e, "Unknown command"} }
	}

	cmd := cmdFunc()
	if err := cmd.Parse(e, cmdOpts[1:]); err != nil {
		cmd = &ErrCmd{e, err.Error()}
	}

	return cmd
}
