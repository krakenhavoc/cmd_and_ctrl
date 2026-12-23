package botarena_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func TestZZTA22Sources(t *testing.T) {
	path := os.Getenv("TA22_SNAP")
	if path == "" {
		t.Skip("probe")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(os.Getenv("CMDCTRL_SCRYFALL_DUMP")); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	var doc struct {
		Snapshot json.RawMessage `json:"snapshot"`
		Player   uuid.UUID       `json:"player"`
	}
	json.Unmarshal(raw, &doc)
	var snap game.GameSnapshot
	json.Unmarshal(doc.Snapshot, &snap)
	g, err := snap.Restore()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range append(game.AuditSourcesRaw(g, doc.Player), game.AuditSources(g, doc.Player)...) {
		t.Log("RAW ", l)
	}
}
