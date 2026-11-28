package schedules

import (
	"context"
	"log/slog"
	"time"
)

// checkInterval bounds how late a run can start. Due times are compared with
// the wall clock, so runs missed during sleep are noticed on the next check.
const checkInterval = 20 * time.Second

// Watch runs the due schedules until the context ends. It is a function, not a
// method of Service, so the frontend cannot call it.
func Watch(ctx context.Context, service *Service) {
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()
	for {
		if err := service.runDue(); err != nil {
			slog.Error("running the scheduled tasks", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
