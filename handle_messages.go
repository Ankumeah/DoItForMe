package main

import (
	"log"
	"strings"

	"github.com/slack-go/slack/slackevents"
	"github.com/slack-go/slack/socketmode"

	"github.com/Ankumeah/DoItForMe/commands"
	"github.com/Ankumeah/DoItForMe/state"
)

func HandleMessages() {
	for e := range state.Conn.Client.Events {
		switch e.Type {
		case socketmode.EventTypeEventsAPI:
			payload, ok := e.Data.(slackevents.EventsAPIEvent)
			if !ok {
				continue
			}

			state.Conn.Client.Ack(*e.Request)

			if payload.Type != slackevents.CallbackEvent {
				continue
			}

			switch e := payload.InnerEvent.Data.(type) {
			case *slackevents.AppMentionEvent:
				go func() {
					if err := ParseMention(e).Handle(); err != nil {
						log.Printf("Error handling mention: %v\n", err)
					}
				}()
			}
		}
	}
}

func ParseMention(e *slackevents.AppMentionEvent) commands.Cmd {
	i := strings.Index(e.Text, state.BotMention)
	if i < 0 {
		log.Println("BotMention not in mentined message. Bot is probably incorrectly set up")
		return &commands.ErrCmd{
			Event:   e,
			Message: "BotMention not in mentioned message. Bot is probably incorrectly set up",
		}
	}

	i += len(state.BotMention)
	if i >= len(e.Text) {
		return &commands.ErrCmd{
			Event:   e,
			Message: "Empty mention",
		}
	}

	end := len(e.Text)
	if foundEnd := strings.Index(e.Text, state.CmdEndToken); foundEnd >= 0 {
		if foundEnd > i {
			end = foundEnd
		}
	}

	cmdRaw := e.Text[i:end]
	cmdOpts := strings.Fields(cmdRaw)
	if len(cmdOpts) < 1 {
		return &commands.ErrCmd{
			Event:   e,
			Message: "No command given",
		}
	}
	cmdFunc, ok := commands.Commands[strings.ToLower(cmdOpts[0])]
	if !ok {
		cmdFunc = func() commands.CmdEntry {
			return commands.CmdEntry{
				Cmd: &commands.ErrCmd{
					Event:   e,
					Message: "Unknown command",
				},
			}
		}
	}

	cmdStr := ""
	if len(cmdOpts) > 1 {
		cmdStr = cmdRaw[strings.Index(cmdRaw, cmdOpts[1]):]
	}

	cmd := cmdFunc().Cmd
	if err := cmd.Parse(e, cmdStr); err != nil {
		cmd = &commands.ErrCmd{
			Event:   e,
			Message: err.Error(),
		}
	}

	return cmd
}
