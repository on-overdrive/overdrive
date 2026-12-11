package bots

import "time"

// usageWindow is the recent span the usage of a bot also counts.
const usageWindow = 7 * 24 * time.Hour

// Tokens counts the tokens a bot used, with what they would cost through the
// API, in dollars.
type Tokens struct {
	Input         int64   `json:"input"`
	Output        int64   `json:"output"`
	CacheCreation int64   `json:"cacheCreation"`
	CacheRead     int64   `json:"cacheRead"`
	Total         int64   `json:"total"`
	Cost          float64 `json:"cost"`
}

// Usage is what a bot consumed, in all and over the last seven days.
type Usage struct {
	// Supported is false for the agents whose usage Overdrive cannot read.
	Supported bool   `json:"supported"`
	All       Tokens `json:"all"`
	Week      Tokens `json:"week"`
}

// TokenCounter reads the tokens an agent used in a folder.
type TokenCounter interface {
	// FolderTokens returns the tokens used in all and since the moment; false
	// when the agent keeps no usage Overdrive reads.
	FolderTokens(providerIdentifier string, folder string, since time.Time) (Tokens, Tokens, bool)
}

// Usage returns the tokens a bot used in all its conversations, the ones it
// held on its own included.
func (service *Service) Usage(botID string) (Usage, error) {
	bot, err := service.bot(botID)
	if err != nil {
		return Usage{}, err
	}
	if service.tokens == nil {
		return Usage{}, nil
	}
	all, week, supported := service.tokens.FolderTokens(bot.ProviderIdentifier, bot.Folder, time.Now().Add(-usageWindow))
	return Usage{Supported: supported, All: all, Week: week}, nil
}
