package commands

import (
	"fmt"
	"strings"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"

	"github.com/Ankumeah/DoItForMe/state"
)

type HelpCmd struct {
	Event *slackevents.AppMentionEvent
}

func init() {
	Commands["help"] = func() CmdEntry {
		return CmdEntry{
			Cmd:   &HelpCmd{},
			Usage: "",
			Desp:  "Print this message",
		}
	}
}

func (c *HelpCmd) Parse(e *slackevents.AppMentionEvent, opts string) error {
	c.Event = e

	return nil
}

func (c *HelpCmd) Handle() error {
	helpText := strings.Builder{}

	for cmdName, cmdFunc := range Commands {
		cmd := cmdFunc()

		helpText.WriteString(
			fmt.Sprintf(
				"%s %s\n%s\n\n",
				cmdName,
				cmd.Usage,
				cmd.Desp,
			),
		)
	}

	_, _, err := state.Conn.Api.PostMessage(
		c.Event.Channel,
		slack.MsgOptionText(
			fmt.Sprintf(
				"<@%s>\n%s",
				c.Event.User,
				helpText.String(),
			),
			false,
		),
	)

	return err
}
