package usage

import "strings"

// tokensPerMillion is the unit of the API prices.
const tokensPerMillion = 1_000_000

// Multipliers of the input price for the prompt cache, unless a model sets
// its own price of a cache read.
const (
	shortCacheWriteMultiplier = 1.25
	longCacheWriteMultiplier  = 2
	cacheReadMultiplier       = 0.1
	// fastSpeedMultiplier is the premium of fast mode over the standard speed.
	fastSpeedMultiplier = 2
	fastSpeed           = "fast"
)

// modelPrice is the API price of a model in dollars per million tokens.
type modelPrice struct {
	input  float64
	output float64
	// cacheRead is zero when it is the usual tenth of the input price.
	cacheRead float64
}

// modelPrices are the first-party API prices, by the start of the model
// identifier: the longer prefixes come first so that they match before the
// shorter ones.
var modelPrices = []struct {
	prefix string
	price  modelPrice
}{
	{"claude-fable-5-2", modelPrice{input: 8, output: 40, cacheRead: 0.20}},
	{"claude-mythos-5-2", modelPrice{input: 8, output: 40, cacheRead: 0.20}},
	{"claude-fable-5-1", modelPrice{input: 10, output: 50, cacheRead: 0.25}},
	{"claude-mythos-5-1", modelPrice{input: 10, output: 50, cacheRead: 0.25}},
	{"claude-fable-5", modelPrice{input: 10, output: 50}},
	{"claude-mythos-5", modelPrice{input: 10, output: 50}},
	{"claude-opus-5-6", modelPrice{input: 4, output: 20, cacheRead: 0.20}},
	{"claude-opus-5-5", modelPrice{input: 4, output: 20, cacheRead: 0.20}},
	{"claude-opus-5", modelPrice{input: 5, output: 25}},
	{"claude-opus-4-8", modelPrice{input: 5, output: 25}},
	{"claude-opus-4-7", modelPrice{input: 5, output: 25}},
	{"claude-opus-4-6", modelPrice{input: 5, output: 25}},
	{"claude-opus-4-5", modelPrice{input: 5, output: 25}},
	{"claude-opus-4", modelPrice{input: 15, output: 75}},
	{"claude-sonnet-5-6", modelPrice{input: 2, output: 10, cacheRead: 0.10}},
	{"claude-sonnet-5-5", modelPrice{input: 2, output: 10, cacheRead: 0.10}},
	{"claude-sonnet-5", modelPrice{input: 2, output: 10}},
	{"claude-sonnet-4", modelPrice{input: 3, output: 15}},
	{"claude-haiku-5-5", modelPrice{input: 0.10, output: 0.50}},
	{"claude-haiku-4-5", modelPrice{input: 1, output: 5}},
}

func priceOf(model string) (modelPrice, bool) {
	for _, each := range modelPrices {
		if strings.HasPrefix(model, each.prefix) {
			return each.price, true
		}
	}
	return modelPrice{}, false
}

// costOf is what an answer would have cost through the API, in dollars;
// false for a model without a known price.
func costOf(model string, speed string, usage Tokens, longCacheWrites int64) (float64, bool) {
	price, known := priceOf(model)
	if !known {
		return 0, false
	}
	cacheRead := price.cacheRead
	if cacheRead == 0 {
		cacheRead = price.input * cacheReadMultiplier
	}
	longCacheWrites = min(longCacheWrites, usage.CacheCreation)
	shortCacheWrites := usage.CacheCreation - longCacheWrites
	dollars := (float64(usage.Input)*price.input +
		float64(usage.Output)*price.output +
		float64(shortCacheWrites)*price.input*shortCacheWriteMultiplier +
		float64(longCacheWrites)*price.input*longCacheWriteMultiplier +
		float64(usage.CacheRead)*cacheRead) / tokensPerMillion
	if speed == fastSpeed {
		dollars *= fastSpeedMultiplier
	}
	return dollars, true
}
