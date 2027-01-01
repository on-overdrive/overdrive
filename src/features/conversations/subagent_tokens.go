package conversations

// SubagentTokens counts the tokens a subagent used, by kind.
type SubagentTokens struct {
	Input         int64 `json:"input"`
	Output        int64 `json:"output"`
	CacheCreation int64 `json:"cacheCreation"`
	CacheRead     int64 `json:"cacheRead"`
	Total         int64 `json:"total"`
}

// UseSubagentTokens sets what counts the tokens of the subagents. It is a
// package function so it does not cross the Wails bridge.
func UseSubagentTokens(service *Service, tokens SubagentTokenSource) {
	service.mutex.Lock()
	service.subagentTokens = tokens
	service.mutex.Unlock()
}

// subagentTokensOf counts the tokens of the transcript of a subagent, none
// without anything to count them.
func (service *Service) subagentTokensOf(transcript string) SubagentTokens {
	service.mutex.Lock()
	source := service.subagentTokens
	service.mutex.Unlock()
	if source == nil {
		return SubagentTokens{}
	}
	return source.TranscriptTokens(transcript)
}
