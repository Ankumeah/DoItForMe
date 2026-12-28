# DoItForMe

DoItForMe is a small convenience bot there to help
you with small tasks right on slack

## What it can do
- `help`: Prints all commands
- `ping`: Just replies with `PONG!`
- `ask <prompt>`: Asks AI and replies (has per user history of up to last 5 mins)
- `exec <cmd>`: Executes a command on the host (exec whitelist must be set) and replies with the output
- `remind <time> [message]`: Pings you back in `time` (represented in [go's time.ParseDuration format](https://pkg.go.dev/time#ParseDuration)) with `message`

## How to run these commands?
Mention the bot in your message and anything from after
the mention will be taken as the command. The end of the
command will be either the end of the message or EOC if
EOC is in the message

### Example
Hi Ian! I do like your idea but you have the exact command a bit off
@DoItForMe ask explain sed EOC take a look at this

## How to host this bot
Check out [env.example](./env.example) first and fill it

### Run natively
> [!NOTE]
> Requires [go](https://go.dev)

```sh
CGO_ENABLED=0 go build \
  -ldflags='-s -w' \
  -o difm \
  .

export $(cat env.example)

./difm
```

### Run with docker
```sh
docker build . -t difm

docker run difm --env-file env.example
```

## PFP
There is a meme [pfp](./pfp.png) I made which you could use if you want
