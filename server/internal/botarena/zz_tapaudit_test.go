package botarena_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func TestTapAuditReplay(t *testing.T) {
	path := os.Getenv("TAPAUDIT_REPLAY")
	if path == "" {
		t.Skip("probe")
	}
	if dump := os.Getenv("CMDCTRL_SCRYFALL_DUMP"); dump != "" {
		idx := cards.NewIndex()
		if _, err := idx.Load(dump); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Snapshot json.RawMessage      `json:"snapshot"`
		Player   uuid.UUID            `json:"player"`
		Card     uuid.UUID            `json:"card"`
		Params   game.CastSpellParams `json:"params"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	var snap game.GameSnapshot
	if err := json.Unmarshal(doc.Snapshot, &snap); err != nil {
		t.Fatal(err)
	}
	g, err := snap.Restore()
	if err != nil {
		t.Fatal(err)
	}
	var locks []string
	if l := os.Getenv("TAPAUDIT_LOCK"); l != "" {
		locks = strings.Split(l, ",")
	}
	for _, h := range game.AuditHeld(g, doc.Player, doc.Card) {
		t.Log("held", h)
	}
	for _, l := range game.AuditSources(g, doc.Player) {
		t.Log(l)
	}
	used, pool, err := game.AuditReplay(g, doc.Player, doc.Card, doc.Params, locks)
	t.Logf("used=%v pool=%d err=%v", used, pool, err)
}
