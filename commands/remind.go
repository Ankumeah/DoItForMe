package commands

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"

	"github.com/Ankumeah/DoItForMe/state"
)

type RemindCmd struct {
	Event   *slackevents.AppMentionEvent
	After   time.Duration
	Message string
}

func init() {
	Commands["remind"] = func() CmdEntry {
		return CmdEntry{
			Cmd:   &RemindCmd{},
			Usage: "<after (use go's time.ParseDuration format)> [message]",
			Desp:  "Reminds you to do something",
		}
	}
}

func (c *RemindCmd) Parse(e *slackevents.AppMentionEvent, opts string) error {
	c.Event = e

	optsFields := strings.Fields(opts)
	if len(optsFields) < 1 {
		return errors.New("Empty reminder")
	}

	t, err := time.ParseDuration(optsFields[0])
	if err != nil {
		return err
	}

	c.After = t

	if len(optsFields) > 1 {
		c.Message = opts[strings.Index(opts, optsFields[1]):]
	}

	return nil
}

func (c *RemindCmd) Handle() error {
	time.Sleep(c.After)

	_, _, err := state.Conn.Api.PostMessage(
		c.Event.Channel,
		slack.MsgOptionText(
			fmt.Sprintf(
				"<@%s> Reminder (%s): %s",
				c.Event.User,
				c.After.String(),
				c.Message,
			),
			false,
		),
	)

	return err
}
