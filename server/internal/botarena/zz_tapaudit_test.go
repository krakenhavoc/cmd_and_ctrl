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
	for _, l := range game.AuditSourcesRaw(g, doc.Player) {
		t.Log("RAW ", l)
	}
	for _, l := range game.AuditSources(g, doc.Player) {
		t.Log(l)
	}
	used, pool, err := game.AuditReplay(g, doc.Player, doc.Card, doc.Params, locks)
	t.Logf("used=%v pool=%d err=%v", used, pool, err)
	if os.Getenv("TAPAUDIT_EVENTS") != "" {
		for _, e := range game.AuditReplayEvents(g, doc.Player, doc.Card, doc.Params, locks) {
			t.Log(e)
		}
	}
}

func TestTapAuditReplayAll(t *testing.T) {
	dir := os.Getenv("TAPAUDIT_REPLAY_DIR")
	if dir == "" {
		t.Skip("probe")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(os.Getenv("CMDCTRL_SCRYFALL_DUMP")); err != nil {
		t.Fatal(err)
	}
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		raw, err := os.ReadFile(dir + "/" + e.Name())
		if err != nil {
			continue
		}
		var doc struct {
			Snapshot json.RawMessage      `json:"snapshot"`
			Player   uuid.UUID            `json:"player"`
			Card     uuid.UUID            `json:"card"`
			Params   game.CastSpellParams `json:"params"`
		}
		if json.Unmarshal(raw, &doc) != nil {
			continue
		}
		var snap game.GameSnapshot
		if json.Unmarshal(doc.Snapshot, &snap) != nil {
			continue
		}
		g, err := snap.Restore()
		if err != nil {
			t.Logf("RESULT %s restore %v", e.Name(), err)
			continue
		}
		used, pool, err := game.AuditReplay(g, doc.Player, doc.Card, doc.Params, nil)
		b, _ := json.Marshal(used)
		t.Logf("RESULT %s %s %d %v", e.Name(), b, pool, err)
	}
}

func TestTapAuditHeld(t *testing.T) {
	path := os.Getenv("TAPAUDIT_REPLAY")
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
		Card     uuid.UUID       `json:"card"`
	}
	json.Unmarshal(raw, &doc)
	var snap game.GameSnapshot
	json.Unmarshal(doc.Snapshot, &snap)
	g, err := snap.Restore()
	if err != nil {
		t.Fatal(err)
	}
	for _, set := range strings.Split(os.Getenv("TAPAUDIT_TAPSETS"), ";") {
		m, costs := game.AuditHeldAfterTapping(g, doc.Player, doc.Card, strings.Split(set, ","))
		t.Logf("tap %s -> held %b %v", set, m, costs)
	}
}
