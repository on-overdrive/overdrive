package usage

import "time"

// Causes of a cache rebuild: what made Claude Code write again to the prompt
// cache what it had read from it, or written to it, one answer earlier.
const (
	// CacheRebuildExpired follows a pause longer than the life of the cache.
	CacheRebuildExpired = "expired"
	// CacheRebuildModelChange follows a change of model: each has its cache.
	CacheRebuildModelChange = "modelChange"
	// CacheRebuildOther is any other, such as a change of the tools.
	CacheRebuildOther = "other"
)

// leastRebuiltShare is the part of the previous context that must be sent
// again for a rebuild: each answer writes a little to the cache anyway.
const leastRebuiltShare = 0.5

// cacheRebuild is a conversation sent again at the full price, though a warm
// cache would have held it.
type cacheRebuild struct {
	at     time.Time
	cause  string
	tokens int64
	// cost is what it cost more than reading the cache, in dollars at the API
	// prices; zero for a model without a known price.
	cost float64
}

// cacheFollower follows the prompt cache of one transcript, answer by answer.
type cacheFollower struct {
	known    bool
	at       time.Time
	model    string
	context  int64
	lifetime time.Duration
}

// follow notes an answer and tells the rebuild it paid for, if any. Every
// answer of the transcript goes through it, oldest first.
func (follower *cacheFollower) follow(each answer) (cacheRebuild, bool) {
	context := each.usage.Input + each.usage.CacheCreation + each.usage.CacheRead
	// A message Claude Code wrote itself asked nothing of the model.
	if context == 0 || each.model == syntheticModel {
		return cacheRebuild{}, false
	}
	previous := *follower
	follower.known, follower.at, follower.model, follower.context = true, each.at, each.model, context
	if each.usage.CacheCreation > 0 || follower.lifetime == 0 {
		follower.lifetime = shortCacheLifetime
		if each.longCacheWrites > 0 {
			follower.lifetime = longCacheLifetime
		}
	}
	if !previous.known {
		return cacheRebuild{}, false
	}
	// A compacted conversation is shorter: only what remains can be rebuilt.
	rebuilt := min(min(previous.context, context)-each.usage.CacheRead, each.usage.CacheCreation)
	if float64(rebuilt) < float64(previous.context)*leastRebuiltShare {
		return cacheRebuild{}, false
	}
	rebuild := cacheRebuild{at: each.at, cause: CacheRebuildOther, tokens: rebuilt}
	switch {
	case each.at.Sub(previous.at) > previous.lifetime:
		rebuild.cause = CacheRebuildExpired
	case each.model != previous.model:
		rebuild.cause = CacheRebuildModelChange
	}
	written, priced := costOf(each.model, each.speed, Tokens{CacheCreation: rebuilt}, min(each.longCacheWrites, rebuilt))
	read, _ := costOf(each.model, each.speed, Tokens{CacheRead: rebuilt}, 0)
	if priced {
		rebuild.cost = written - read
	}
	return rebuild, true
}

// rebuildShares adds up the rebuilds by local day and cause: the tokens sent
// again, what they cost more, and how many times it happened.
func rebuildShares(rebuilds []cacheRebuild) []DayShare {
	counter := newShareCounter()
	for _, each := range rebuilds {
		counter.add(each.at.Local().Format(dayLayout), each.cause, each.tokens, each.cost, 1)
	}
	return counter.shares()
}
