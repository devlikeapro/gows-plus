package gows

import (
	"runtime/debug"

	"github.com/go-co-op/gocron/v2"
	"github.com/google/uuid"
)

// BuildCron creates the scheduler for the periodic jobs of the session
// A failed job is only logged, it runs again at the next scheduled time
func (gows *GoWS) BuildCron() (gocron.Scheduler, error) {
	listeners := gocron.WithEventListeners(
		gocron.AfterJobRunsWithError(func(_ uuid.UUID, name string, err error) {
			gows.Log.Errorf("Error running cron job '%v': %v", name, err)
		}),
		// Without it a panic in a job stops the whole process
		gocron.AfterJobRunsWithPanic(func(_ uuid.UUID, name string, _ any) {
			gows.Log.Errorf("Panic happened in cron job '%v'. Stack: %s", name, debug.Stack())
		}),
	)
	cron, err := gocron.NewScheduler(gocron.WithGlobalJobOptions(listeners))
	if err != nil {
		return nil, err
	}
	return cron, nil
}
