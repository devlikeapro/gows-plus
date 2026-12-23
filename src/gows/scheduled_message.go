package gows

import (
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
)

const scheduledMessagePostSuccess = "SUCCESS"

// IsScheduledMessage checks if it's a sealed message waiting for its reveal key
func IsScheduledMessage(msg *waE2E.Message) bool {
	return msg.GetConditionalRevealMessage() != nil
}

// BuildRevealedMessage builds the plain message with the original id and the scheduled time
func BuildRevealedMessage(sealed *events.Message, key []byte, scheduledAt time.Time) (*events.Message, error) {
	inner, err := whatsmeow.DecryptConditionalRevealMessage(sealed.Message.GetConditionalRevealMessage(), key)
	if err != nil {
		return nil, err
	}
	secret := sealed.Message.GetMessageContextInfo().GetMessageSecret()
	if len(secret) > 0 && len(inner.GetMessageContextInfo().GetMessageSecret()) == 0 {
		if inner.MessageContextInfo == nil {
			inner.MessageContextInfo = &waE2E.MessageContextInfo{}
		}
		inner.MessageContextInfo.MessageSecret = secret
	}

	revealed := *sealed
	revealed.RawMessage = inner
	revealed.SourceWebMsg = nil
	revealed.UnwrapRaw()
	revealed.Info.Timestamp = scheduledAt
	if scheduledAt.IsZero() {
		revealed.Info.Timestamp = time.Now()
	}
	return &revealed, nil
}
