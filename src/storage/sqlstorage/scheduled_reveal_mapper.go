package sqlstorage

import (
	"encoding/json"
	"time"

	"github.com/devlikeapro/gows/storage"
)

type ScheduledRevealMapper struct {
}

var _ Mapper[storage.ScheduledReveal] = (*ScheduledRevealMapper)(nil)
var scheduledRevealMapper = &ScheduledRevealMapper{}

func (f *ScheduledRevealMapper) ToFields(entity *storage.ScheduledReveal) map[string]interface{} {
	return map[string]interface{}{
		"id":         entity.RevealKeyID,
		"created_at": time.Now().Unix(),
	}
}

func (f *ScheduledRevealMapper) Marshal(entity *storage.ScheduledReveal) ([]byte, error) {
	return json.Marshal(entity)
}

func (f *ScheduledRevealMapper) Unmarshal(data []byte, entity *storage.ScheduledReveal) error {
	return json.Unmarshal(data, entity)
}
