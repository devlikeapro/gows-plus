package server

import (
	"errors"
	"testing"
	"time"

	"github.com/devlikeapro/gows/gows"
	"github.com/devlikeapro/gows/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
)

type fakeMessageStorage struct {
	storage.MessageStorage
	messages []*storage.StoredMessage
	err      error
}

func (f fakeMessageStorage) GetChatMessages(types.JID, storage.MessageFilter, storage.Pagination, bool) ([]*storage.StoredMessage, error) {
	return f.messages, f.err
}

func newClientWithMessages(messages fakeMessageStorage) *gows.GoWS {
	return &gows.GoWS{
		Client:  &whatsmeow.Client{Log: waLog.Noop},
		Storage: &storage.Storage{Messages: messages},
	}
}

func storedMessage(source types.MessageSource, timestamp time.Time) *storage.StoredMessage {
	return &storage.StoredMessage{
		Message: &events.Message{
			Info: types.MessageInfo{MessageSource: source, ID: "MSGID", Timestamp: timestamp},
		},
	}
}

func TestGetLastMessageKey_DirectChat(t *testing.T) {
	jid := types.NewJID("123", types.DefaultUserServer)
	timestamp := time.Unix(1700000000, 0)
	source := types.MessageSource{Chat: jid, Sender: jid, IsFromMe: true}
	cli := newClientWithMessages(fakeMessageStorage{
		messages: []*storage.StoredMessage{storedMessage(source, timestamp)},
	})

	key, last, err := getLastMessageKey(cli, jid)

	require.NoError(t, err)
	assert.Equal(t, jid.String(), key.GetRemoteJID())
	assert.Equal(t, "MSGID", key.GetID())
	assert.True(t, key.GetFromMe())
	assert.Nil(t, key.Participant)
	assert.Equal(t, timestamp, last)
}

func TestGetLastMessageKey_GroupHasParticipantWithoutDevice(t *testing.T) {
	jid := types.NewJID("123-456", types.GroupServer)
	sender := types.JID{User: "789", Device: 5, Server: types.DefaultUserServer}
	source := types.MessageSource{Chat: jid, Sender: sender, IsGroup: true}
	cli := newClientWithMessages(fakeMessageStorage{
		messages: []*storage.StoredMessage{storedMessage(source, time.Now())},
	})

	key, _, err := getLastMessageKey(cli, jid)

	require.NoError(t, err)
	assert.Equal(t, "789@s.whatsapp.net", key.GetParticipant())
}

func TestGetLastMessageKey_NoMessages(t *testing.T) {
	cli := newClientWithMessages(fakeMessageStorage{})

	key, last, err := getLastMessageKey(cli, types.NewJID("123", types.DefaultUserServer))

	require.NoError(t, err)
	assert.Nil(t, key)
	assert.WithinDuration(t, time.Now(), last, time.Minute)
}

func TestGetLastMessageKey_StorageError(t *testing.T) {
	storageErr := errors.New("boom")
	cli := newClientWithMessages(fakeMessageStorage{err: storageErr})

	_, _, err := getLastMessageKey(cli, types.NewJID("123", types.DefaultUserServer))

	assert.ErrorIs(t, err, storageErr)
}
