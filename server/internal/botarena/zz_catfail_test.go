package botarena_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func TestZZCatFailReplay(t *testing.T) {
	path := os.Getenv("CATFAIL")
	if path == "" {
		t.Skip("probe")
	}
	idx := cards.NewIndex()
	if _, err := idx.Load(os.Getenv("CMDCTRL_SCRYFALL_DUMP")); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	var doc struct {
		Snapshot json.RawMessage            `json:"snapshot"`
		Player   uuid.UUID                  `json:"player"`
		Source   uuid.UUID                  `json:"source"`
		Index    int                        `json:"index"`
		Params   game.ActivateAbilityParams `json:"params"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	var snap game.GameSnapshot
	json.Unmarshal(doc.Snapshot, &snap)
	g, err := snap.Restore()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range game.AuditSourcesRaw(g, doc.Player) {
		t.Log("RAW ", l)
	}
	t.Log("err:", g.ActivateCatalogAbility(doc.Player, doc.Source, doc.Index, doc.Params))
}
