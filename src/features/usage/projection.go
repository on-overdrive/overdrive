package usage

import "time"

// Projection extends the usage of a window at its recent pace.
type Projection struct {
	// RatePerHour is the share of the limit used per hour, from a linear
	// regression over the samples of the window.
	RatePerHour float64 `json:"ratePerHour"`
	// LimitAt is when the limit would be reached, nil when not before the reset.
	LimitAt *time.Time `json:"limitAt"`
	// PercentageAtReset is the share expected when the window resets, capped at 100.
	PercentageAtReset float64 `json:"percentageAtReset"`
}

// point is a sample of one window: hours since its start and percentage used.
type point struct {
	hours      float64
	percentage float64
}

// project fits a line through the points, by least squares, and extends it
// to the reset. With fewer than two points the start of the window, at zero,
// anchors the line. Nil when nothing can be told.
func project(points []point, startsAt time.Time, resetsAt time.Time, now time.Time) *Projection {
	if len(points) < 2 {
		points = append([]point{{hours: 0, percentage: 0}}, points...)
	}
	if len(points) < 2 {
		return nil
	}
	var sumX, sumY, sumXX, sumXY float64
	for _, each := range points {
		sumX += each.hours
		sumY += each.percentage
		sumXX += each.hours * each.hours
		sumXY += each.hours * each.percentage
	}
	count := float64(len(points))
	denominator := count*sumXX - sumX*sumX
	if denominator == 0 {
		return nil
	}
	slope := (count*sumXY - sumX*sumY) / denominator
	intercept := (sumY - slope*sumX) / count

	// The line goes through the latest sample: the pace comes from the
	// history, the level from now.
	last := points[len(points)-1]
	offset := last.percentage - (intercept + slope*last.hours)
	at := func(hours float64) float64 { return intercept + offset + slope*hours }

	resetHours := resetsAt.Sub(startsAt).Hours()
	projection := &Projection{RatePerHour: slope, PercentageAtReset: min(100, max(last.percentage, at(resetHours)))}
	if slope > 0 && at(resetHours) >= 100 {
		hours := (100 - intercept - offset) / slope
		limitAt := startsAt.Add(time.Duration(hours * float64(time.Hour)))
		if limitAt.Before(now) {
			limitAt = now
		}
		projection.LimitAt = &limitAt
	}
	return projection
}
