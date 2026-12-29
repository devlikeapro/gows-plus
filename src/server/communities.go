package server

import (
	"context"
	"fmt"

	__ "github.com/devlikeapro/gows/proto"
	"go.mau.fi/whatsmeow/types"
)

func (s *Server) CreateCommunity(ctx context.Context, req *__.CreateCommunityRequest) (*__.Json, error) {
	cli, err := s.Sm.Get(req.GetSession().GetId())
	if err != nil {
		return nil, err
	}
	community, err := cli.CreateCommunity(ctx, req.GetName())
	if err != nil {
		return nil, err
	}
	return toJson(community)
}

func (s *Server) GetCommunityGroups(ctx context.Context, req *__.JidRequest) (*__.JsonList, error) {
	cli, err := s.Sm.Get(req.GetSession().GetId())
	if err != nil {
		return nil, err
	}
	jid, err := types.ParseJID(req.GetJid())
	if err != nil {
		return nil, err
	}
	groups, err := cli.GetSubGroups(ctx, jid)
	if err != nil {
		return nil, err
	}
	return toJsonList(groups)
}

func (s *Server) LinkCommunityGroup(ctx context.Context, req *__.CommunityGroupRequest) (*__.Empty, error) {
	cli, err := s.Sm.Get(req.GetSession().GetId())
	if err != nil {
		return nil, err
	}
	community, group, err := parseCommunityGroup(req)
	if err != nil {
		return nil, err
	}
	err = cli.LinkGroup(ctx, community, group)
	if err != nil {
		return nil, err
	}
	return &__.Empty{}, nil
}

func (s *Server) UnlinkCommunityGroup(ctx context.Context, req *__.CommunityGroupRequest) (*__.Empty, error) {
	cli, err := s.Sm.Get(req.GetSession().GetId())
	if err != nil {
		return nil, err
	}
	community, group, err := parseCommunityGroup(req)
	if err != nil {
		return nil, err
	}
	err = cli.UnlinkGroup(ctx, community, group)
	if err != nil {
		return nil, err
	}
	return &__.Empty{}, nil
}

func parseCommunityGroup(req *__.CommunityGroupRequest) (community types.JID, group types.JID, err error) {
	community, err = types.ParseJID(req.GetCommunityJid())
	if err != nil {
		return community, group, fmt.Errorf("failed to parse community JID (%s): %w", req.GetCommunityJid(), err)
	}
	group, err = types.ParseJID(req.GetGroupJid())
	if err != nil {
		return community, group, fmt.Errorf("failed to parse group JID (%s): %w", req.GetGroupJid(), err)
	}
	return community, group, nil
}
