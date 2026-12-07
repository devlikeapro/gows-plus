package gows

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
)

func TestGetLIDsForPNsAboveSQLiteVariableLimit(t *testing.T) {
	ctx := context.Background()
	dsn := "file:" + filepath.Join(t.TempDir(), "gows.db") + "?_foreign_keys=on"

	const known = 40000
	pns := make([]types.JID, 0, known+1)
	mappings := make([]store.LIDMapping, 0, known)
	for i := 0; i < known; i++ {
		pn := types.NewJID(fmt.Sprintf("1%010d", i), types.DefaultUserServer)
		lid := types.NewJID(fmt.Sprintf("2%014d", i), types.HiddenUserServer)
		pns = append(pns, pn)
		mappings = append(mappings, store.LIDMapping{LID: lid, PN: pn})
	}
	unknown := types.NewJID("19999999999", types.DefaultUserServer)
	pns = append(pns, unknown)

	writer, err := sqlstore.New(ctx, "sqlite3", dsn, nil)
	require.NoError(t, err)
	require.NoError(t, writer.LIDMap.PutManyLIDMappings(ctx, mappings))
	require.NoError(t, writer.Close())

	// Reopen the store: after a restart the in-memory LID cache is empty
	container, err := sqlstore.New(ctx, "sqlite3", dsn, nil)
	require.NoError(t, err)
	defer container.Close()

	lids, err := getLIDsForPNs(ctx, container.LIDMap, pns)
	require.NoError(t, err)
	require.Len(t, lids, known)
	for _, m := range mappings {
		require.Equal(t, m.LID, lids[m.PN])
	}
	require.NotContains(t, lids, unknown)
}
