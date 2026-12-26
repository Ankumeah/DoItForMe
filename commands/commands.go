package commands

import (
	"github.com/slack-go/slack/slackevents"
)

type Cmd interface {
	Parse(e *slackevents.AppMentionEvent, opts []string) error
	Handle() error
}

var Commands = map[string]func() Cmd{
	"ping": func() Cmd { return &PingCmd{} },
	"ask":  func() Cmd { return &AskCmd{} },
}
