package usage

import (
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

const (
	// calibrationGap is the longest time between two samples whose growth
	// is put down to the answers given between them: over a longer pause,
	// usage from claude.ai or another computer weighs too much.
	calibrationGap = 30 * time.Minute
	// minimumCalibrationPercentage is the growth of a limit, over the
	// samples kept, needed before its price per percent is trusted: Claude
	// Code reports whole percents.
	minimumCalibrationPercentage = 5
	// calibrationLifetime is how long a calibration is reused before the
	// transcripts are read again.
	calibrationLifetime = 10 * time.Minute
)

// calibration is what one percent of each limit costs at the API prices,
// learnt from the history; zero while unknown.
type calibration struct {
	dollarsPerPercent map[string]float64
	at                time.Time
}

// ResumeShare estimates how much of each plan limit of Claude resuming a
// conversation of Claude Code would use: its context is written to the
// prompt cache again once the cache expired, read from it otherwise.
//
// The limits are only known as shares, so the price of one percent is learnt
// from the history: what the answers of Claude Code on this computer cost at
// the API prices while a limit grew. Nil when neither limit can be told.
func (tracker *Tracker) ResumeShare(model string, contextTokens int, cacheWarm bool, longCache bool) *domain.PlanShare {
	tokens := Tokens{CacheCreation: int64(contextTokens)}
	longWrites := int64(0)
	if cacheWarm {
		tokens = Tokens{CacheRead: int64(contextTokens)}
	} else if longCache {
		longWrites = int64(contextTokens)
	}
	dollars, priced := costOf(model, "", tokens, longWrites)
	if !priced || dollars <= 0 {
		return nil
	}
	rates := tracker.calibrate()
	used := tracker.usedPercentages()
	share := &domain.PlanShare{}
	for window, target := range map[string]**domain.LimitShare{WindowFiveHour: &share.FiveHour, WindowSevenDay: &share.SevenDay} {
		if rate := rates[window]; rate > 0 {
			*target = &domain.LimitShare{Percentage: dollars / rate, UsedPercentage: used[window]}
		}
	}
	if share.FiveHour == nil && share.SevenDay == nil {
		return nil
	}
	return share
}

// usedPercentages returns the share of each limit used now: the latest report,
// or after a launch, the latest sample whose window has not reset.
func (tracker *Tracker) usedPercentages() map[string]float64 {
	tracker.mutex.RLock()
	defer tracker.mutex.RUnlock()
	now := tracker.now()
	used := map[string]float64{}
	if count := len(tracker.history); count > 0 {
		last := tracker.history[count-1]
		if last.FiveHourResetsAt.After(now) {
			used[WindowFiveHour] = last.FiveHour
		}
		if last.SevenDayResetsAt.After(now) {
			used[WindowSevenDay] = last.SevenDay
		}
	}
	if window := current(tracker.account.FiveHour, now); window != nil {
		used[WindowFiveHour] = window.UsedPercentage
	}
	if window := current(tracker.account.SevenDay, now); window != nil {
		used[WindowSevenDay] = window.UsedPercentage
	}
	return used
}

// calibrate returns the price of one percent of each limit, reading the
// transcripts again once the last calibration is old.
func (tracker *Tracker) calibrate() map[string]float64 {
	now := tracker.now()
	tracker.mutex.RLock()
	cached := tracker.calibration
	samples := append([]Sample(nil), tracker.history...)
	tracker.mutex.RUnlock()
	if cached.dollarsPerPercent != nil && now.Sub(cached.at) < calibrationLifetime {
		return cached.dollarsPerPercent
	}
	rates := map[string]float64{}
	since := now.Add(-learningSpan)
	if tracker.projectsDirectory != "" && len(samples) > 1 {
		answers := readAnswers(tracker.projectsDirectory, since)
		for _, window := range []string{WindowFiveHour, WindowSevenDay} {
			rates[window] = dollarsPerPercent(samples, answers, window, since)
		}
	}
	tracker.mutex.Lock()
	tracker.calibration = calibration{dollarsPerPercent: rates, at: now}
	tracker.mutex.Unlock()
	return rates
}

// dollarsPerPercent is what one percent of a limit cost at the API prices
// since a moment: the cost of the answers given between two close samples of
// the same window, over what the limit grew between them. A growth without
// any answer came from elsewhere and is left out. Zero while the limit grew
// too little to tell.
func dollarsPerPercent(samples []Sample, answers []answer, window string, since time.Time) float64 {
	percentage := func(sample Sample) (float64, time.Time) {
		if window == WindowSevenDay {
			return sample.SevenDay, sample.SevenDayResetsAt
		}
		return sample.FiveHour, sample.FiveHourResetsAt
	}
	grown, spent := 0.0, 0.0
	for position := 1; position < len(samples); position++ {
		previous, current := samples[position-1], samples[position]
		if previous.At.Before(since) || current.At.Sub(previous.At) > calibrationGap {
			continue
		}
		before, previousResetsAt := percentage(previous)
		after, resetsAt := percentage(current)
		if previousResetsAt.IsZero() || !previousResetsAt.Equal(resetsAt) || after < before {
			continue
		}
		cost := 0.0
		for _, each := range answers {
			if each.priced && each.at.After(previous.At) && !each.at.After(current.At) {
				cost += each.cost
			}
		}
		if cost == 0 {
			continue
		}
		grown += after - before
		spent += cost
	}
	if grown < minimumCalibrationPercentage {
		return 0
	}
	return spent / grown
}
