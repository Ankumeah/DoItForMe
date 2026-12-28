package commands

import (
	"fmt"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"

	"github.com/Ankumeah/DoItForMe/state"
)

type PingCmd struct {
	Event *slackevents.AppMentionEvent
}

func init() {
	Commands["ping"] = func() CmdEntry {
		return CmdEntry{
			Cmd:   &PingCmd{},
			Usage: "",
			Desp:  "Just reponds with PONG!",
		}
	}
}

func (c *PingCmd) Parse(e *slackevents.AppMentionEvent, opts string) error {
	c.Event = e

	return nil
}

func (c *PingCmd) Handle() error {
	_, _, err := state.Conn.Api.PostMessage(
		c.Event.Channel,
		slack.MsgOptionText(
			fmt.Sprintf("<@%s> PONG!", c.Event.User),
			false,
		),
	)

	return err
}
