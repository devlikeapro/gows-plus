package gows

import (
	"context"
	"errors"

	"go.mau.fi/whatsmeow"
	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/types"
)

var ErrCommunityNameRequired = errors.New("community name is required")

// CreateCommunity creates a community. The server creates its announcement group (and the
// general chat) on its own.
//
// It does not go through whatsmeow's CreateGroup with IsParent: that one also sends the
// defaults of a plain group (member_add_mode, ephemeral, membership_approval_mode) and
// the server answers 400 bad-request to them, see https://github.com/tulir/whatsmeow/pull/1379
func (gows *GoWS) CreateCommunity(ctx context.Context, name string) (*types.GroupInfo, error) {
	if name == "" {
		return nil, ErrCommunityNameRequired
	}
	internals := gows.DangerousInternals()
	resp, err := internals.SendGroupIQ(ctx, "set", types.GroupServerJID, buildCreateCommunityNode(name))
	if err != nil {
		return nil, err
	}
	node, ok := resp.GetOptionalChildByTag("group")
	if !ok {
		return nil, &whatsmeow.ElementMissingError{Tag: "group", In: "response to create community query"}
	}
	return internals.ParseGroupNode(&node)
}

func buildCreateCommunityNode(name string) waBinary.Node {
	return waBinary.Node{
		Tag:   "create",
		Attrs: waBinary.Attrs{"subject": name},
		Content: []waBinary.Node{
			{
				Tag:   "parent",
				Attrs: waBinary.Attrs{"default_membership_approval_mode": "request_required"},
			},
			{Tag: "create_general_chat"},
		},
	}
}
