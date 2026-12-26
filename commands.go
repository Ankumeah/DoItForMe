package main

import (
	"fmt"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"
)

type Cmd interface {
	Parse(e *slackevents.AppMentionEvent, opts []string) error
	Handle() error
}

var Commands = map[string]func() Cmd{
	"ping": func() Cmd { return &PingCmd{} },
}

type PingCmd struct {
	Event *slackevents.AppMentionEvent
}

func (c *PingCmd) Parse(e *slackevents.AppMentionEvent, opts []string) error {
	c.Event = e

	return nil
}

func (c *PingCmd) Handle() error {
	_, _, err := Conn.Api.PostMessage(
		c.Event.Channel,
		slack.MsgOptionText(
			fmt.Sprintf("<@%s> PONG!", c.Event.User),
			false,
		),
	)

	return err
}

type ErrCmd struct {
	Event   *slackevents.AppMentionEvent
	Message string
}

func (c *ErrCmd) Parse(e *slackevents.AppMentionEvent, opts []string) error { return nil }

func (c *ErrCmd) Handle() error {
	_, _, err := Conn.Api.PostMessage(
		c.Event.Channel,
		slack.MsgOptionText(
			fmt.Sprintf("<@%s> An error occurced: %v", c.Event.User, c.Message),
			false,
		),
	)

	return err
}
