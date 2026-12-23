package gows

import (
	"time"

	"github.com/go-co-op/gocron/v2"
)

const (
	// Messages can be scheduled up to 14 days ahead
	scheduledMessageRetention       = 30 * 24 * time.Hour
	scheduledMessageCleanupDelay    = 10 * time.Minute
	scheduledMessageCleanupInterval = 24 * time.Hour
)

// AttachScheduledMessageCleanupJobs deletes old scheduled messages and reveals periodically
func (gows *GoWS) AttachScheduledMessageCleanupJobs() error {
	// Delete old scheduled messages
	_, err := gows.cron.NewJob(
		gocron.DurationJob(scheduledMessageCleanupInterval),
		gocron.NewTask(func() error {
			before := time.Now().Add(-scheduledMessageRetention)
			return gows.Storage.ScheduledMessages.DeleteScheduledMessagesBefore(before)
		}),
		gocron.WithName("delete old scheduled messages"),
		gocron.WithStartAt(gocron.WithStartDateTime(time.Now().Add(scheduledMessageCleanupDelay))),
		gocron.WithStartAtGrace(scheduledMessageCleanupInterval),
	)
	if err != nil {
		return err
	}

	// Delete old scheduled reveals (aka keys)
	_, err = gows.cron.NewJob(
		gocron.DurationJob(scheduledMessageCleanupInterval),
		gocron.NewTask(func() error {
			before := time.Now().Add(-scheduledMessageRetention)
			return gows.Storage.ScheduledReveals.DeleteScheduledRevealsBefore(before)
		}),
		gocron.WithName("delete old scheduled reveals"),
		gocron.WithStartAt(gocron.WithStartDateTime(time.Now().Add(scheduledMessageCleanupDelay))),
		gocron.WithStartAtGrace(scheduledMessageCleanupInterval),
	)
	if err != nil {
		return err
	}
	return nil
}
