package commands

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"os/exec"
	"strings"
	"time"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"

	"github.com/Ankumeah/DoItForMe/state"
)

// NOTE
//
// This command allows RCE so make sure you
// correctly set up the whitelist
// By default this is not even registered,
// to use it, set EXEC_WHITELIST env var to a non
// empty string in the format id1,id2

var execCmdWhitelist = map[string]struct{}{}

type ExecCmd struct {
	Event *slackevents.AppMentionEvent
	Cmd   string
}

func init() {
	// Wait in a goroutine so that env gets loaded and we dont block
	// Is this cursed? yes but this is my codebase bitch, fork it if you
	// dont like it
	go func() {
		time.Sleep(time.Second * 10)
		if state.Env.ExecWhitelist != "" {
			log.Println("exec command enabled. Make sure you know what you are doing")

			Commands["exec"] = func() CmdEntry {
				return CmdEntry{
					Cmd:   &ExecCmd{},
					Usage: "<cmd>",
					Desp:  "Execute a command on the host (whitelisted)",
				}
			}

			for user := range strings.SplitSeq(state.Env.ExecWhitelist, ",") {
				execCmdWhitelist[user] = struct{}{}
			}
		}
	}()
}

// Go really should have way to split a string in term args style
func (c *ExecCmd) Parse(e *slackevents.AppMentionEvent, opts string) error {
	if _, ok := execCmdWhitelist[e.User]; !ok {
		return errors.New("User not in exec whitelist")
	}

	c.Cmd = opts
	c.Event = e

	return nil
}

func (c *ExecCmd) Handle() error {
	buf := bytes.NewBuffer(nil)

	cmd := exec.Command("sh", "-c", c.Cmd)
	cmd.Stdout = buf
	cmd.Stderr = buf

	if err := cmd.Run(); err != nil {
		if _, ok := errors.AsType[*exec.ExitError](err); !ok {
			return err
		}
	}

	_, _, err := state.Conn.Api.PostMessage(
		c.Event.Channel,
		slack.MsgOptionText(
			fmt.Sprintf(
				"<@%s> Ran command `%s`\n"+
					"Output:\n"+
					"```\n%s\n```",
				c.Event.User,
				c.Cmd,
				buf.String(),
			),
			false,
		),
	)

	return err
}
