package sqlstorage

import (
	"time"

	"github.com/devlikeapro/gows/storage"
)

type ScheduledMessageMapper struct {
	*MessageMapper
}

var _ Mapper[storage.StoredMessage] = (*ScheduledMessageMapper)(nil)
var scheduledMessageMapper = &ScheduledMessageMapper{messageMapper}

func (f *ScheduledMessageMapper) ToFields(entity *storage.StoredMessage) map[string]interface{} {
	return map[string]interface{}{
		"id":            entity.Info.ID,
		"reveal_key_id": entity.Message.Message.GetConditionalRevealMessage().GetRevealKeyID(),
		"created_at":    time.Now().Unix(),
	}
}
