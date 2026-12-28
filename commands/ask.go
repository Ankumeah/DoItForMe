package commands

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"

	"github.com/Ankumeah/DoItForMe/state"
)

type askCmdMsg struct {
	Role    string    `json:"role"`
	Message string    `json:"message"`
	Time    time.Time `json:"time"`
}

var askCmdSystemMsg = askCmdMsg{
	Role: "system",
	Message: `
    This is the system prompt.
    Whatever is said here is most important and to be always known and followed
    You are a bot named DoItForMe made by Ankumeah.
    You work as a friendly and helpful AI within slack.
    When you are asked questions, be consice and positive.
    Ask for more details when you need it rather then guessing.
    Anything after this line is not a system prompt.
  `,
}

var askCmdHist = map[string][]askCmdMsg{}
var askCmdMU = sync.Mutex{}

func askCmdAddPrompt(user string, role string, prompt string) string {
	askCmdMU.Lock()
	defer askCmdMU.Unlock()

	if len(askCmdHist[user]) < 1 {
		askCmdHist[user] = append(askCmdHist[user], askCmdMsg{
			Role:    askCmdSystemMsg.Role,
			Message: askCmdSystemMsg.Message,
			Time:    time.Now(),
		})
	}

	askCmdHist[user] = append(askCmdHist[user], askCmdMsg{
		Role:    role,
		Message: prompt,
		Time:    time.Now(),
	})

	return prompt
}

func askCmdGetPrompt(user string, prompt string) string {
	askCmdAddPrompt(user, "user", prompt)

	// We ignore the error cus nothing here is unmarshalable (for now)
	hist, _ := json.Marshal(askCmdHist[user])

	return string(hist)
}

type AskCmd struct {
	Event  *slackevents.AppMentionEvent
	Prompt string
}

func init() {
	Commands["ask"] = func() CmdEntry {
		return CmdEntry{
			Cmd:   &AskCmd{},
			Usage: "<prompt>",
			Desp:  "Ask an AI (history up to 5 mins)",
		}
	}

	go func() {
		for {
			select {
			case <-time.Tick(time.Minute * 5):
				func() {
					askCmdMU.Lock()
					defer askCmdMU.Unlock()

					for user, msgs := range askCmdHist {
						for i, msg := range msgs {
							if msg.Time.Add(time.Minute * 5).Before(time.Now()) {
								msgs = append(msgs[:i], msgs[i+1:]...)
							} else {
								break
							}
						}

						if len(msgs) < 1 {
							delete(askCmdHist, user)
						}
					}
				}()
			}
		}
	}()
}

func (c *AskCmd) Parse(e *slackevents.AppMentionEvent, opts string) error {
	c.Event = e
	c.Prompt = opts

	if len(c.Prompt) < 1 {
		return errors.New("Prompt cant be empty")
	}

	return nil
}

func (c *AskCmd) Handle() error {
	resp, err := askCmdCallAiAPI(c.Event.User, c.Prompt)
	if err != nil {
		return err
	}

	_, _, err = state.Conn.Api.PostMessage(
		c.Event.Channel,
		slack.MsgOptionText(
			fmt.Sprintf("<@%s> %s", c.Event.User, resp),
			false,
		),
	)

	return err
}

func askCmdCallAiAPI(user string, prompt string) (string, error) {
	buf := bytes.NewBuffer(nil)

	// Prepare to burn your eyes
	_ = json.NewEncoder(buf).Encode( // Ignore error for same reason as above
		struct {
			Model    string `json:"model"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}{
			"openrouter/free",
			[]struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			}{
				{
					Role:    "user",
					Content: askCmdGetPrompt(user, prompt),
				},
			},
		},
	)

	req, err := http.NewRequest(
		http.MethodPost,
		"https://openrouter.ai/api/v1/chat/completions",
		buf,
	)
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+state.Env.AIToken)

	resp, err := state.HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		reason, err := io.ReadAll(resp.Body)
		if err != nil { // We are cooked
			// Cry about it
		}
		return "", errors.New(fmt.Sprintf("AI api returned non 200 status code: %v", string(reason)))
	}

	data := struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}{}

	if err := json.NewDecoder(
		resp.Body,
	).Decode(&data); err != nil {
		return "", err
	}

	if len(data.Choices) < 1 {
		return "", errors.New("AI api returned no choices")
	}

	return askCmdAddPrompt(user, "AI", data.Choices[0].Message.Content), nil
}
