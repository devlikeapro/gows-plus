package gows

import (
	"fmt"
	"time"

	"github.com/devlikeapro/gows/storage"
	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// MessageRef points to a message in a chat.
type MessageRef struct {
	Key       *waCommon.MessageKey
	Timestamp time.Time
}

// GetLastMessageRef returns the last stored message in the chat.
// The ref is empty if there are no messages in the storage.
func (gows *GoWS) GetLastMessageRef(jid types.JID) (MessageRef, error) {
	messages, err := gows.Storage.Messages.GetChatMessages(
		jid,
		storage.MessageFilter{},
		storage.Pagination{Limit: 1, Offset: 0},
		true,
	)
	if err != nil {
		gows.Log.Errorf("Failed to fetch last message for %s: %v", jid, err)
		return MessageRef{}, fmt.Errorf("failed to fetch last message for %s: %w", jid, err)
	}
	if len(messages) == 0 || messages[0] == nil {
		gows.Log.Warnf("No messages found for %s", jid)
		return MessageRef{}, nil
	}

	info := messages[0].Info
	key := &waCommon.MessageKey{
		RemoteJID: proto.String(jid.String()),
		FromMe:    proto.Bool(info.IsFromMe),
		ID:        proto.String(info.ID),
	}
	if info.IsGroup {
		key.Participant = proto.String(info.Sender.ToNonAD().String())
	}
	return MessageRef{Key: key, Timestamp: info.Timestamp}, nil
}
