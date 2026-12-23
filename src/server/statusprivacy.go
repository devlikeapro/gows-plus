package server

import (
	"context"
	"fmt"

	"github.com/devlikeapro/gows/proto"
)

// GetStatusPrivacy reads (never changes) the status privacy lists of the session:
// who receives my status. Each element is a JSON object
// {"Type": "contacts|whitelist|blacklist", "List": ["<jid>", ...], "IsDefault": bool}.
// The default list is always the first one.
func (s *Server) GetStatusPrivacy(ctx context.Context, req *__.Session) (*__.JsonList, error) {
	cli, err := s.Sm.Get(req.GetId())
	if err != nil {
		return nil, err
	}
	lists, err := cli.GetStatusPrivacy(ctx)
	if err != nil {
		return nil, fmt.Errorf("error getting status privacy: %w", err)
	}
	return toJsonList(lists)
}
