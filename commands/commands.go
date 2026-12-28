package commands

import (
	"github.com/slack-go/slack/slackevents"
)

type Cmd interface {
	Parse(e *slackevents.AppMentionEvent, opts string) error
	Handle() error
}

type CmdEntry struct {
	Cmd   Cmd
	Usage string
	Desp  string
}

var Commands = map[string]func() CmdEntry{}
