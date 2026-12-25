package main

import (
	"log"
	"os"
)

var env = map[string]string{
	"SLACK_BOT_TOKEN": "",
	"SLACK_APP_TOKEN": "",
}

func LoadEnv() {
	for e := range env {
		_e, ok := os.LookupEnv(e)
		if !ok {
			log.Fatalf("Error: env var %s unset. Exiting\n", e)
		}

		env[e] = _e
	}

	Env.SlackAppToken = env["SLACK_APP_TOKEN"]
	Env.SlackBotToken = env["SLACK_BOT_TOKEN"]
}
