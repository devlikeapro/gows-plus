package gows

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

// The server rejects the request with 400 when any plain-group node is sent along
func TestBuildCreateCommunityNode_OnlyCommunityNodes(t *testing.T) {
	node := buildCreateCommunityNode("My Community")

	assert.Equal(t, "create", node.Tag)
	assert.Equal(t, "My Community", node.Attrs["subject"])
	var tags []string
	for _, child := range node.GetChildren() {
		tags = append(tags, child.Tag)
	}
	assert.Equal(t, []string{"parent", "create_general_chat"}, tags)
}

func TestCreateCommunity_NameRequired(t *testing.T) {
	_, err := (&GoWS{}).CreateCommunity(context.Background(), "")
	assert.ErrorIs(t, err, ErrCommunityNameRequired)
}
