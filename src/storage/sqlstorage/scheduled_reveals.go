package sqlstorage

import (
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/devlikeapro/gows/storage"
)

type SqlScheduledRevealStore struct {
	*EntityRepository[storage.ScheduledReveal]
}

var _ storage.ScheduledRevealStorage = (*SqlScheduledRevealStore)(nil)

func (gc *GContainer) NewScheduledRevealStorage() *SqlScheduledRevealStore {
	repo := NewEntityRepository[storage.ScheduledReveal](
		gc.db,
		ScheduledRevealsTable,
		scheduledRevealMapper,
	)
	return &SqlScheduledRevealStore{
		repo,
	}
}

func (s SqlScheduledRevealStore) UpsertScheduledReveal(reveal *storage.ScheduledReveal) error {
	return s.UpsertOne(reveal)
}

func (s SqlScheduledRevealStore) GetScheduledReveal(revealKeyID string) (*storage.ScheduledReveal, error) {
	return s.GetById(revealKeyID)
}

func (s SqlScheduledRevealStore) DeleteScheduledReveal(revealKeyID string) error {
	return s.DeleteById(revealKeyID)
}

func (s SqlScheduledRevealStore) DeleteScheduledRevealsBefore(before time.Time) error {
	conditions := []sq.Sqlizer{
		sq.Lt{"created_at": before.Unix()},
	}
	return s.DeleteBy(conditions)
}
