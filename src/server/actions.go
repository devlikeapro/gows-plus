package server

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/devlikeapro/gows/gows"
	"github.com/devlikeapro/gows/proto"
	"github.com/devlikeapro/gows/storage"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/appstate"
	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

func (s *Server) GetProfilePicture(ctx context.Context, req *__.ProfilePictureRequest) (*__.ProfilePictureResponse, error) {
	jid, err := types.ParseJID(req.GetJid())
	if err != nil {
		return nil, err
	}

	cli, err := s.Sm.Get(req.GetSession().GetId())
	if err != nil {
		return nil, err
	}
	info, err := cli.GetProfilePictureInfo(ctx, jid, &whatsmeow.GetProfilePictureParams{
		Preview: false,
	})
	if errors.Is(err, whatsmeow.ErrProfilePictureNotSet) {
		return &__.ProfilePictureResponse{Url: ""}, nil
	}
	if errors.Is(err, whatsmeow.ErrProfilePictureUnauthorized) {
		return &__.ProfilePictureResponse{Url: ""}, nil
	}
	if err != nil {
		return nil, err
	}

	return &__.ProfilePictureResponse{Url: info.URL}, nil
}

func (s *Server) CheckPhones(ctx context.Context, req *__.CheckPhonesRequest) (*__.CheckPhonesResponse, error) {
	cli, err := s.Sm.Get(req.GetSession().GetId())
	if err != nil {
		return nil, err
	}

	phones := make([]string, len(req.Phones))
	for i, p := range req.Phones {
		// start with +
		if p[0] != '+' {
			p = "+" + p
		}
		phones[i] = p
	}

	res, err := cli.IsOnWhatsApp(ctx, phones)
	if err != nil {
		return nil, err
	}

	infos := make([]*__.PhoneInfo, len(res))
	for i, r := range res {
		infos[i] = &__.PhoneInfo{
			Phone:      r.Query,
			Jid:        r.JID.String(),
			Registered: r.IsIn,
			Pn:         r.PhoneNumber.String(),
		}
	}
	return &__.CheckPhonesResponse{Infos: infos}, nil
}

// getLastMessageKey returns the key and the timestamp of the last stored message in the chat.
// The key is nil and the timestamp is the current time if there are no messages in the storage.
func getLastMessageKey(cli *gows.GoWS, jid types.JID) (*waCommon.MessageKey, time.Time, error) {
	messages, err := cli.Storage.Messages.GetChatMessages(
		jid,
		storage.MessageFilter{},
		storage.Pagination{Limit: 1, Offset: 0},
		true,
	)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("failed to fetch last message for %s: %w", jid, err)
	}
	if len(messages) == 0 || messages[0] == nil {
		cli.Log.Warnf("No messages found for %s", jid)
		return nil, time.Now(), nil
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
	return key, info.Timestamp, nil
}

// MarkChatUnread marks a chat as read or unread via app state patch
func (s *Server) MarkChatUnread(ctx context.Context, req *__.ChatUnreadRequest) (*__.Empty, error) {
	cli, err := s.Sm.Get(req.GetSession().GetId())
	if err != nil {
		return nil, err
	}
	jid, err := types.ParseJID(req.GetJid())
	if err != nil {
		return nil, err
	}

	lastKey, lastMessageTimestamp, err := getLastMessageKey(cli, jid)
	if err != nil {
		cli.Log.Errorf("MarkChatUnread: %v", err)
		return nil, err
	}
	var lastKeys []*waCommon.MessageKey
	if lastKey != nil {
		lastKeys = []*waCommon.MessageKey{lastKey}
	}

	patch := gows.BuildChatUnread(jid, req.GetRead(), lastKeys, lastMessageTimestamp)
	if err = cli.SendAppState(ctx, patch); err != nil {
		return nil, err
	}
	return &__.Empty{}, nil
}

// ArchiveChat archives or unarchives a chat via app state patch.
// WhatsApp also unpins the chat when it gets archived.
func (s *Server) ArchiveChat(ctx context.Context, req *__.ChatArchiveRequest) (*__.Empty, error) {
	cli, err := s.Sm.Get(req.GetSession().GetId())
	if err != nil {
		return nil, err
	}
	jid, err := types.ParseJID(req.GetJid())
	if err != nil {
		return nil, err
	}

	lastKey, lastMessageTimestamp, err := getLastMessageKey(cli, jid)
	if err != nil {
		cli.Log.Errorf("ArchiveChat: %v", err)
		return nil, err
	}

	patch := appstate.BuildArchive(jid, req.GetArchive(), lastMessageTimestamp, lastKey)
	if err = cli.SendAppState(ctx, patch); err != nil {
		return nil, err
	}
	return &__.Empty{}, nil
}
