package commands

import (
	"fmt"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"

	"github.com/Ankumeah/DoItForMe/state"
)

type ErrCmd struct {
	Event   *slackevents.AppMentionEvent
	Message string
}

func (c *ErrCmd) Parse(e *slackevents.AppMentionEvent, opts []string) error { return nil }

func (c *ErrCmd) Handle() error {
	_, _, err := state.Conn.Api.PostMessage(
		c.Event.Channel,
		slack.MsgOptionText(
			fmt.Sprintf("<@%s> An error occurced: %v", c.Event.User, c.Message),
			false,
		),
	)

	return err
}
