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
	if err := operation.askBeforeBot(current, actionAgent, *bot, text); err != nil {
		return nil, err
	}
	return operation.ports.Bots.Send(current.invocation.TaskID, *bot, text)
}

func (operation *commands) reactAsBot(current *call) (any, error) {
	bot := current.flags.String("bot", "", "")
	event := current.flags.String("on", "", "")
	prompt := current.flags.String("prompt", "", "")
	off := current.flags.Bool("off", false, "")
	if err := current.parse(0); err != nil {
		return nil, err
	}
	text := strings.TrimSpace(current.text(*prompt))
	switch {
	case *event == "":
		return nil, usage("bot react: choose the event with --on")
	case *off == (text != ""):
		return nil, usage("bot react: give --prompt, or --off to stop reacting")
	case operation.ports.Bots == nil:
		return nil, usage("bot react: bots are not available")
	case *bot == "" && current.invocation.TaskID == "":
		return nil, usage("bot react: choose the bot with --bot")
	}
	if text != "" && *bot != "" {
		if err := operation.askBeforeBot(current, actionBotReaction, *bot, text); err != nil {
			return nil, err
		}
	}
	return operation.ports.Bots.React(current.invocation.TaskID, *bot, *event, text)
}

// askBeforeBot asks the user before a prompt reaches a bot that works without a
// sandbox. A bot whose name is not exactly one of them counts as such.
func (operation *commands) askBeforeBot(current *call, action Action, name string, prompt string) error {
	if !current.caller.Confined {
		return nil
	}
	bots, err := operation.ports.Bots.List()
	if err != nil {
		return err
	}
	for _, bot := range bots {
		if bot.Name == name && operation.ports.Agents.Sandboxed(bot.Agent) {
			return nil
		}
	}
	return operation.askWhenConfined(current, Question{Action: action, Subject: name, Detail: prompt})
}

func (operation *commands) tellAsBot(current *call) (any, error) {
	message := current.flags.String("message", "", "")
	if err := current.parse(0); err != nil {
		return nil, err
	}
	text := strings.TrimSpace(current.text(*message))
	switch {
	case text == "":
		return nil, usage("bot tell: write the message with --message")
	case operation.ports.Bots == nil:
		return nil, usage("bot tell: bots are not available")
	case current.invocation.TaskID == "":
		return nil, usage("bot tell: only a bot tells the user something")
	}
	if err := operation.ports.Bots.Tell(current.invocation.TaskID, current.invocation.AgentID, text); err != nil {
		return nil, err
	}
	return map[string]bool{"told": true}, nil
}
