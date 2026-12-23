package gows

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	gowsLog "github.com/devlikeapro/gows/log"
	"github.com/devlikeapro/gows/storage"
	"github.com/go-co-op/gocron/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mau.fi/util/jsontime"
	"go.mau.fi/util/random"
	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waHistorySync"
	"go.mau.fi/whatsmeow/proto/waWeb"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"go.mau.fi/whatsmeow/util/gcmutil"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
)

const (
	testDialect     = "sqlite3"
	testRevealKeyID = "reveal-key-1"
	testScheduledID = "SCHEDULED1"
)

var (
	testPeerLID     = types.NewJID("111111111111111", types.HiddenUserServer)
	testPeerPN      = types.NewJID("22222222222", types.DefaultUserServer)
	testOtherLID    = types.NewJID("333333333333333", types.HiddenUserServer)
	testGroup       = types.NewJID("444444444444444444", types.GroupServer)
	testRevealKey   = bytes.Repeat([]byte{7}, 32)
	testSecret      = bytes.Repeat([]byte{9}, 32)
	testSentAt      = time.Unix(1700000000, 0)
	testScheduledAt = time.Unix(1700003600, 0)
)

func newScheduledTestSession(t *testing.T, address string) *GoWS {
	t.Helper()
	return newScheduledTestSessionWithStorage(t, address, StorageConfig{Messages: true})
}

func newScheduledTestSessionWithStorage(t *testing.T, address string, config StorageConfig) *GoWS {
	t.Helper()
	gows, err := BuildSession(
		context.Background(),
		gowsLog.Stdout("test", "ERROR", false),
		testDialect,
		address,
		nil,
		config,
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		// Events are sent and stored in the background, let them finish before closing
		drainEvents(gows)
		gows.Stop()
	})
	return gows
}

func drainEvents(gows *GoWS) {
	for {
		select {
		case _, ok := <-gows.GetEventChannel():
			if !ok {
				return
			}
		case <-time.After(100 * time.Millisecond):
			return
		}
	}
}

func testDatabase(t *testing.T) string {
	return "file:" + filepath.Join(t.TempDir(), "gows.db") + "?_foreign_keys=on&_busy_timeout=10000"
}

func sealedMessage(t *testing.T, chat, sender types.JID, text string) *events.Message {
	t.Helper()
	plaintext, err := proto.Marshal(&waE2E.Message{Conversation: &text})
	require.NoError(t, err)
	iv := random.Bytes(12)
	ciphertext, err := gcmutil.Encrypt(testRevealKey, iv, plaintext, nil)
	require.NoError(t, err)
	event := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: chat, Sender: sender, IsGroup: chat.Server == types.GroupServer},
			ID:            testScheduledID,
			Timestamp:     testSentAt,
		},
		RawMessage: &waE2E.Message{
			MessageContextInfo: &waE2E.MessageContextInfo{MessageSecret: testSecret},
			ConditionalRevealMessage: &waE2E.ConditionalRevealMessage{
				EncPayload:                   ciphertext,
				EncIV:                        iv,
				ConditionalRevealMessageType: waE2E.ConditionalRevealMessage_SCHEDULED_MESSAGE.Enum(),
				RevealKeyID:                  proto.String(testRevealKeyID),
			},
		},
	}
	return event.UnwrapRaw()
}

func ownSealedMessage(t *testing.T, text string) *events.Message {
	event := sealedMessage(t, testPeerLID, testOtherLID, text)
	event.Info.IsFromMe = true
	event.Info.MsgMetaInfo.ScheduledMessage = &types.ScheduledMessageMeta{
		ScheduledTimestamp: testScheduledAt,
		RevealKeyID:        testRevealKeyID,
		RevealKey:          testRevealKey,
	}
	return event
}

func reveal(chat types.JID) *events.ScheduledMessageReveal {
	return &events.ScheduledMessageReveal{
		ChatJID:            chat,
		RevealKeyID:        testRevealKeyID,
		RevealKey:          testRevealKey,
		ScheduledTimestamp: jsontime.U(testScheduledAt),
	}
}

func posted(status string) *events.ScheduledMessagePost {
	return &events.ScheduledMessagePost{ChatJID: testPeerLID, RevealKeyID: testRevealKeyID, Status: status}
}

func unschedule(chat, sender types.JID) *events.Message {
	return &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: chat, Sender: sender},
			ID:            "UNSCHEDULE1",
		},
		Message: &waE2E.Message{ProtocolMessage: &waE2E.ProtocolMessage{
			Type: waE2E.ProtocolMessage_MESSAGE_UNSCHEDULE.Enum(),
			Key:  &waCommon.MessageKey{ID: proto.String(testScheduledID)},
		}},
	}
}

// nextMessage skips everything but plain messages, returns nil if there is none
func nextMessage(gows *GoWS, timeout time.Duration) *events.Message {
	deadline := time.After(timeout)
	for {
		select {
		case event := <-gows.GetEventChannel():
			msg, ok := event.(*events.Message)
			if ok && isRealMessage(msg) {
				return msg
			}
		case <-deadline:
			return nil
		}
	}
}

func expectMessage(t *testing.T, gows *GoWS, text string) *events.Message {
	t.Helper()
	msg := nextMessage(gows, 5*time.Second)
	require.NotNil(t, msg)
	require.Equal(t, text, msg.Message.GetConversation())
	return msg
}

// expectNoMessage also gives the storage time to process the previous events
func expectNoMessage(t *testing.T, gows *GoWS) {
	t.Helper()
	require.Nil(t, nextMessage(gows, 100*time.Millisecond))
}

func expectNothingStored(t *testing.T, gows *GoWS) {
	t.Helper()
	require.Eventually(t, func() bool {
		_, err := gows.Storage.ScheduledMessages.GetScheduledMessageByRevealKeyID(testRevealKeyID)
		_, revealErr := gows.Storage.ScheduledReveals.GetScheduledReveal(testRevealKeyID)
		return errors.Is(err, storage.ErrNotFound) && errors.Is(revealErr, storage.ErrNotFound)
	}, 5*time.Second, 10*time.Millisecond)
}

func expectStored(t *testing.T, gows *GoWS, isReal bool, text string) {
	t.Helper()
	require.Eventually(t, func() bool {
		stored, err := gows.Storage.Messages.GetMessage(testScheduledID)
		return err == nil && stored.IsReal == isReal && stored.Message.Message.GetConversation() == text
	}, 5*time.Second, 10*time.Millisecond)

	sort := storage.Sort{Field: "timestamp", Order: storage.SortDesc}
	listed, err := gows.Storage.Messages.GetAllMessages(storage.MessageFilter{}, sort, storage.Pagination{}, false)
	require.NoError(t, err)
	if isReal {
		assert.Len(t, listed, 1)
	} else {
		assert.Empty(t, listed)
	}
}

func TestScheduledMessage_MessageThenReveal(t *testing.T) {
	gows := newScheduledTestSession(t, testDatabase(t))

	gows.handleEvent(sealedMessage(t, testGroup, testPeerLID, "hello"))
	expectNoMessage(t, gows)
	expectStored(t, gows, false, "")

	gows.handleEvent(reveal(testGroup))
	msg := expectMessage(t, gows, "hello")
	assert.Equal(t, testScheduledID, msg.Info.ID)
	assert.Equal(t, testGroup, msg.Info.Chat)
	assert.Equal(t, testPeerLID, msg.Info.Sender)
	assert.True(t, testScheduledAt.Equal(msg.Info.Timestamp))
	assert.Equal(t, testSecret, msg.Message.GetMessageContextInfo().GetMessageSecret())

	expectStored(t, gows, true, "hello")
	expectNothingStored(t, gows)

	// Duplicate message alone is not sent again and doesn't replace the real one
	gows.handleEvent(sealedMessage(t, testGroup, testPeerLID, "hello"))
	expectNoMessage(t, gows)
	expectStored(t, gows, true, "hello")
}

func TestScheduledMessage_MessagesStorageDisabled(t *testing.T) {
	gows := newScheduledTestSessionWithStorage(t, testDatabase(t), StorageConfig{})

	gows.handleEvent(sealedMessage(t, testGroup, testPeerLID, "hello"))
	expectNoMessage(t, gows)

	gows.handleEvent(reveal(testGroup))
	expectMessage(t, gows, "hello")
}

func TestScheduledMessage_RevealThenMessage(t *testing.T) {
	gows := newScheduledTestSession(t, testDatabase(t))

	gows.handleEvent(reveal(testPeerLID))
	expectNoMessage(t, gows)

	gows.handleEvent(sealedMessage(t, testPeerLID, testPeerLID, "hello"))
	expectMessage(t, gows, "hello")
	expectNoMessage(t, gows)
}

func TestScheduledMessage_MessageAndRevealTogether(t *testing.T) {
	gows := newScheduledTestSession(t, testDatabase(t))
	for range 30 {
		gows.handleEvent(sealedMessage(t, testPeerLID, testPeerLID, "hello"))
		gows.handleEvent(reveal(testPeerLID))
		expectMessage(t, gows, "hello")
		expectNothingStored(t, gows)
	}
	expectNoMessage(t, gows)
}

func TestScheduledMessage_SurvivesRestart(t *testing.T) {
	address := testDatabase(t)
	gows := newScheduledTestSession(t, address)
	gows.handleEvent(sealedMessage(t, testPeerLID, testPeerLID, "hello"))
	expectNoMessage(t, gows)
	gows.Stop()

	gows = newScheduledTestSession(t, address)
	gows.handleEvent(reveal(testPeerLID))
	expectMessage(t, gows, "hello")
}

func TestScheduledMessage_OwnMessage(t *testing.T) {
	gows := newScheduledTestSession(t, testDatabase(t))
	gows.Store.LID = testOtherLID

	gows.handleEvent(ownSealedMessage(t, "mine"))
	// The key is known, but the message is not sent yet
	gows.handleEvent(posted("FAILURE"))
	event := reveal(testPeerLID)
	event.SenderJID = testOtherLID
	gows.handleEvent(event)
	expectNoMessage(t, gows)

	gows.handleEvent(posted("SUCCESS"))
	msg := expectMessage(t, gows, "mine")
	assert.True(t, msg.Info.IsFromMe)
	assert.True(t, testScheduledAt.Equal(msg.Info.Timestamp))
	expectNoMessage(t, gows)
}

func TestScheduledMessage_RevealByPhoneNumber(t *testing.T) {
	gows := newScheduledTestSession(t, testDatabase(t))

	gows.handleEvent(sealedMessage(t, testPeerLID, testPeerLID, "hello"))
	gows.handleEvent(reveal(testPeerPN))
	msg := expectMessage(t, gows, "hello")
	assert.Equal(t, testPeerLID, msg.Info.Chat)
}

func TestScheduledMessage_WrongRevealKey(t *testing.T) {
	gows := newScheduledTestSession(t, testDatabase(t))

	gows.handleEvent(sealedMessage(t, testPeerLID, testPeerLID, "hello"))
	event := reveal(testPeerLID)
	event.RevealKey = bytes.Repeat([]byte{8}, 32)
	gows.handleEvent(event)
	expectNoMessage(t, gows)

	gows.handleEvent(reveal(testPeerLID))
	expectMessage(t, gows, "hello")
}

func TestScheduledMessage_Unschedule(t *testing.T) {
	device := testPeerLID
	device.Device = 5
	for _, sender := range []types.JID{testPeerLID, device} {
		gows := newScheduledTestSession(t, testDatabase(t))
		gows.handleEvent(sealedMessage(t, testGroup, testPeerLID, "hello"))
		expectNoMessage(t, gows)

		gows.handleEvent(unschedule(testGroup, sender))
		expectNoMessage(t, gows)
		expectNothingStored(t, gows)
		_, err := gows.Storage.Messages.GetMessage(testScheduledID)
		require.ErrorIs(t, err, storage.ErrNotFound)

		gows.handleEvent(reveal(testGroup))
		expectNoMessage(t, gows)
	}
}

func TestScheduledMessage_UnscheduleByAnotherSender(t *testing.T) {
	gows := newScheduledTestSession(t, testDatabase(t))
	gows.handleEvent(sealedMessage(t, testGroup, testPeerLID, "hello"))
	expectNoMessage(t, gows)

	gows.handleEvent(unschedule(testGroup, testOtherLID))
	expectNoMessage(t, gows)
	expectStored(t, gows, false, "")

	gows.handleEvent(reveal(testGroup))
	expectMessage(t, gows, "hello")
}

func TestScheduledMessage_FromHistory(t *testing.T) {
	gows := newScheduledTestSession(t, testDatabase(t))
	conv := &waHistorySync.Conversation{Messages: []*waHistorySync.HistorySyncMsg{{
		Message: &waWeb.WebMessageInfo{
			Key: &waCommon.MessageKey{
				ID:        proto.String(testScheduledID),
				RemoteJID: proto.String(testPeerLID.String()),
			},
			Message:          sealedMessage(t, testPeerLID, testPeerLID, "hello").RawMessage,
			MessageTimestamp: proto.Uint64(uint64(testSentAt.Unix())),
		},
	}}}

	gows.storageEventHandler.saveHistoryForOneChat(conv, testPeerLID)
	expectNoMessage(t, gows)
	expectStored(t, gows, false, "")

	gows.handleEvent(reveal(testPeerLID))
	expectMessage(t, gows, "hello")
	expectStored(t, gows, true, "hello")
}

func TestScheduledMessage_OwnMessagePostedFirst(t *testing.T) {
	gows := newScheduledTestSession(t, testDatabase(t))

	gows.handleEvent(posted("SUCCESS"))
	expectNoMessage(t, gows)

	gows.handleEvent(ownSealedMessage(t, "mine"))
	expectMessage(t, gows, "mine")
}

func TestScheduledMessage_DeleteOld(t *testing.T) {
	gows := newScheduledTestSession(t, testDatabase(t))
	messages := gows.Storage.ScheduledMessages
	reveals := gows.Storage.ScheduledReveals
	sealed := sealedMessage(t, testGroup, testPeerLID, "hello")
	require.NoError(t, messages.UpsertScheduledMessage(&storage.StoredMessage{Message: sealed}))
	require.NoError(t, reveals.UpsertScheduledReveal(&storage.ScheduledReveal{RevealKeyID: testRevealKeyID}))

	before := time.Now().Add(-time.Hour)
	require.NoError(t, messages.DeleteScheduledMessagesBefore(before))
	require.NoError(t, reveals.DeleteScheduledRevealsBefore(before))
	_, err := messages.GetScheduledMessage(testScheduledID)
	require.NoError(t, err)
	_, err = reveals.GetScheduledReveal(testRevealKeyID)
	require.NoError(t, err)

	before = time.Now().Add(time.Hour)
	require.NoError(t, messages.DeleteScheduledMessagesBefore(before))
	require.NoError(t, reveals.DeleteScheduledRevealsBefore(before))
	expectNothingStored(t, gows)
}

func TestScheduledMessage_DeleteOldByCron(t *testing.T) {
	address := testDatabase(t)
	gows := newScheduledTestSession(t, address)
	sealed := sealedMessage(t, testGroup, testPeerLID, "hello")
	old := &storage.ScheduledReveal{RevealKeyID: testRevealKeyID}
	fresh := &storage.ScheduledReveal{RevealKeyID: "reveal-key-2"}
	require.NoError(t, gows.Storage.ScheduledMessages.UpsertScheduledMessage(&storage.StoredMessage{Message: sealed}))
	require.NoError(t, gows.Storage.ScheduledReveals.UpsertScheduledReveal(old))
	require.NoError(t, gows.Storage.ScheduledReveals.UpsertScheduledReveal(fresh))

	db, err := sql.Open(testDialect, address)
	require.NoError(t, err)
	defer db.Close()
	_, err = db.Exec("UPDATE gows_scheduled_messages SET created_at = 1")
	require.NoError(t, err)
	_, err = db.Exec("UPDATE gows_scheduled_reveals SET created_at = 1 WHERE id = 'reveal-key-1'")
	require.NoError(t, err)

	gows.cron.Start()
	gows.cron.Start()
	jobs := gows.cron.Jobs()
	require.Len(t, jobs, 2)
	for _, job := range jobs {
		nextRun, err := job.NextRun()
		require.NoError(t, err)
		assert.WithinDuration(t, time.Now().Add(10*time.Minute), nextRun, time.Minute)
		require.NoError(t, job.RunNow())
	}
	expectNothingStored(t, gows)
	_, err = gows.Storage.ScheduledReveals.GetScheduledReveal(fresh.RevealKeyID)
	require.NoError(t, err)

	// The second stop must not wait for the cron again, start after stop does nothing
	started := time.Now()
	gows.Stop()
	gows.Stop()
	gows.cron.Start()
	assert.Less(t, time.Since(started), 5*time.Second)
}

type errorLog struct {
	waLog.Logger
	errors chan string
}

func (l *errorLog) Errorf(msg string, args ...interface{}) {
	l.errors <- fmt.Sprintf(msg, args...)
}

func TestCron_FailedJobIsLogged(t *testing.T) {
	address := testDatabase(t)
	gows := newScheduledTestSession(t, address)
	log := &errorLog{gows.Log, make(chan string, 10)}
	gows.Log = log
	require.NoError(t, gows.Storage.ScheduledReveals.UpsertScheduledReveal(
		&storage.ScheduledReveal{RevealKeyID: testRevealKeyID},
	))

	db, err := sql.Open(testDialect, address)
	require.NoError(t, err)
	defer db.Close()
	_, err = db.Exec("UPDATE gows_scheduled_reveals SET created_at = 1")
	require.NoError(t, err)
	_, err = db.Exec("DROP TABLE gows_scheduled_messages")
	require.NoError(t, err)

	// One failed job doesn't affect the other one
	gows.cron.Start()
	for _, job := range gows.cron.Jobs() {
		require.NoError(t, job.RunNow())
	}
	assert.Contains(t, <-log.errors, "Error running cron job 'delete old scheduled messages'")
	require.Eventually(t, func() bool {
		_, err := gows.Storage.ScheduledReveals.GetScheduledReveal(testRevealKeyID)
		return errors.Is(err, storage.ErrNotFound)
	}, 5*time.Second, 10*time.Millisecond)

	// Panic is logged too
	job, err := gows.cron.NewJob(
		gocron.DurationJob(time.Hour),
		gocron.NewTask(func() { panic("oops") }),
		gocron.WithName("panic"),
	)
	require.NoError(t, err)
	require.NoError(t, job.RunNow())
	stack := <-log.errors
	assert.Contains(t, stack, "Panic happened in cron job 'panic'")
	assert.Contains(t, stack, "TestCron_FailedJobIsLogged")
	assert.Contains(t, <-log.errors, "oops")
}
