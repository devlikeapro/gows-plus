package sqlstorage

import (
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/devlikeapro/gows/storage"
	"go.mau.fi/whatsmeow/types"
)

type SqlScheduledMessageStore struct {
	*EntityRepository[storage.StoredMessage]
}

var _ storage.ScheduledMessageStorage = (*SqlScheduledMessageStore)(nil)

func (gc *GContainer) NewScheduledMessageStorage() *SqlScheduledMessageStore {
	repo := NewEntityRepository[storage.StoredMessage](
		gc.db,
		ScheduledMessagesTable,
		scheduledMessageMapper,
	)
	return &SqlScheduledMessageStore{
		repo,
	}
}

func (s SqlScheduledMessageStore) UpsertScheduledMessage(msg *storage.StoredMessage) error {
	return s.UpsertOne(msg)
}

func (s SqlScheduledMessageStore) GetScheduledMessage(id types.MessageID) (*storage.StoredMessage, error) {
	return s.GetById(id)
}

func (s SqlScheduledMessageStore) GetScheduledMessageByRevealKeyID(
	revealKeyID string,
) (*storage.StoredMessage, error) {
	conditions := []sq.Sqlizer{
		sq.Eq{"reveal_key_id": revealKeyID},
	}
	return s.GetBy(conditions)
}

func (s SqlScheduledMessageStore) DeleteScheduledMessage(id types.MessageID) (bool, error) {
	query, args, err := sq.Delete(s.table.Name).Where(sq.Eq{"id": id}).ToSql()
	if err != nil {
		return false, err
	}
	result, err := s.db.Exec(query, args...)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

func (s SqlScheduledMessageStore) DeleteScheduledMessagesBefore(before time.Time) error {
	conditions := []sq.Sqlizer{
		sq.Lt{"created_at": before.Unix()},
	}
	return s.DeleteBy(conditions)
}
