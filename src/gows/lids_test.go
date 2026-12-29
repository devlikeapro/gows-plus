package gows

import (
	"context"
	"testing"

	"github.com/devlikeapro/gows/storage"
	"github.com/stretchr/testify/assert"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
	waLog "go.mau.fi/whatsmeow/util/log"
)

type fakeLIDStore struct {
	store.LIDStore
	lids map[types.JID]types.JID
}

func (f *fakeLIDStore) GetManyLIDsForPNs(_ context.Context, pns []types.JID) (map[types.JID]types.JID, error) {
	result := make(map[types.JID]types.JID)
	for _, pn := range pns {
		if lid, ok := f.lids[pn]; ok {
			result[pn] = lid
		}
	}
	return result, nil
}

func (f *fakeLIDStore) GetLIDForPN(_ context.Context, pn types.JID) (types.JID, error) {
	return f.lids[pn], nil
}

func TestAddressChatsByLID(t *testing.T) {
	pn := types.NewJID("11111111111", types.DefaultUserServer)
	lid := types.NewJID("111111111111111", types.HiddenUserServer)
	unmapped := types.NewJID("22222222222", types.DefaultUserServer)
	otherLid := types.NewJID("333333333333333", types.HiddenUserServer)
	group := types.NewJID("444444444444444444", types.GroupServer)

	device := &store.Device{LIDs: &fakeLIDStore{lids: map[types.JID]types.JID{pn: lid}}}
	gows := &GoWS{Client: &whatsmeow.Client{Store: device}}

	chats := []*storage.StoredChat{{Jid: pn, Name: "John"}, {Jid: unmapped}, {Jid: otherLid}, {Jid: group}}
	assert.NoError(t, gows.AddressChatsByLID(context.Background(), chats))

	assert.Equal(t, lid, chats[0].Jid)
	assert.Equal(t, "John", chats[0].Name)
	assert.Equal(t, unmapped, chats[1].Jid)
	assert.Equal(t, otherLid, chats[2].Jid)
	assert.Equal(t, group, chats[3].Jid)
}

func TestResolveChatLid(t *testing.T) {
	pn := types.NewJID("11111111111", types.DefaultUserServer)
	lid := types.NewJID("111111111111111", types.HiddenUserServer)
	unmapped := types.NewJID("22222222222", types.DefaultUserServer)
	group := types.NewJID("444444444444444444", types.GroupServer)

	// The client is not connected, so the server lookup for the unmapped number fails
	device := &store.Device{LIDs: &fakeLIDStore{lids: map[types.JID]types.JID{pn: lid}}}
	gows := &GoWS{Client: whatsmeow.NewClient(device, waLog.Noop)}

	cases := map[types.JID]types.JID{pn: lid, lid: lid, unmapped: unmapped, group: group}
	for jid, expected := range cases {
		actual, err := gows.ResolveChatLid(context.Background(), jid)
		assert.NoError(t, err)
		assert.Equal(t, expected, actual)
	}
}
