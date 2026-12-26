package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	//	"time"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"

	"github.com/Ankumeah/DoItForMe/state"
)

//type askCmdMsg struct {
//  Role string `json:"role"`
//  Message string `json:"message"`
//  Time time.Time `json:"time"`
//}
//
//var askCmdHist = map[string]askCmdMsg{}

type AskCmd struct {
	Event  *slackevents.AppMentionEvent
	Prompt string
}

func (c *AskCmd) Parse(e *slackevents.AppMentionEvent, opts []string) error {
	c.Event = e
	c.Prompt = strings.Join(opts, " ")

	if len(c.Prompt) < 1 {
		return errors.New("Prompt cant be empty")
	}

	return nil
}

func (c *AskCmd) Handle() error {
	resp, err := askCmdCallAiAPI(c.Prompt)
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

func askCmdCallAiAPI(prompt string) (string, error) {
	body := strings.NewReader(
		fmt.Sprintf(`
      {
        "model": "openrouter/free",
        "messages": [
          {
            "role": "user",
            "content": "%s"
          }
        ]
      }
    `, prompt),
	)

	req, err := http.NewRequest(
		http.MethodPost,
		"https://openrouter.ai/api/v1/chat/completions",
		body,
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

	return data.Choices[0].Message.Content, nil
}
