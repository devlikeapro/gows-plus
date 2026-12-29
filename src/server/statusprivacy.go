package server

import (
	"context"

	"github.com/devlikeapro/gows/proto"
)

// GetStatusPrivacy returns the default status privacy - who receives the account's statuses.
func (s *Server) GetStatusPrivacy(ctx context.Context, req *__.Session) (*__.Json, error) {
	cli, err := s.Sm.Get(req.GetId())
	if err != nil {
		return nil, err
	}
	privacies, err := cli.GetStatusPrivacy(ctx)
	if err != nil {
		return nil, err
	}
	// Never empty, the default one always goes first
	return toJson(privacies[0])
}
