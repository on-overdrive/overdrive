package cli

import "strings"

func (operation *commands) listBots(current *call) (any, error) {
	if err := current.parse(0); err != nil {
		return nil, err
	}
	if operation.ports.Bots == nil {
		return []Bot{}, nil
	}
	return operation.ports.Bots.List()
}

func (operation *commands) sendToBot(current *call) (any, error) {
	bot := current.flags.String("bot", "", "")
	message := current.flags.String("message", "", "")
	if err := current.parse(0); err != nil {
		return nil, err
	}
	text := strings.TrimSpace(current.text(*message))
	switch {
	case strings.TrimSpace(*bot) == "":
		return nil, usage("bot send: choose the bot with --bot")
	case text == "":
		return nil, usage("bot send: write the message with --message")
	case operation.ports.Bots == nil:
		return nil, usage("bot send: bots are not available")
	}
	return operation.ports.Bots.Send(current.invocation.TaskID, *bot, text)
}
