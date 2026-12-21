package heuristic

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func loadStrengthPosition(t *testing.T, id string) aiseat.Input {
	t.Helper()
	f, err := os.Open("../suite/testdata/strength/" + id + ".json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var pos struct {
		Input aiseat.Input `json:"input"`
	}
	if err := json.NewDecoder(zr).Decode(&pos); err != nil {
		t.Fatal(err)
	}
	return pos.Input
}

func handCard(t *testing.T, st *state, name string) *protocol.CardView {
	t.Helper()
	hand := st.seatHand()
	for i := range hand {
		if hand[i].Name == name {
			return &hand[i]
		}
	}
	t.Fatalf("%s is not in hand", name)
	return nil
}

// TestAnIdleEquipmentGoesBeforeRemoval pins #6768's
// judged-4cb170f6-613-s3: with Swiftfoot Boots out and no creature of the
// bot's to wear it, the cleanup discard gives up Lightning Greaves, not
// Swords to Plowshares with Adeline across the table.
func TestAnIdleEquipmentGoesBeforeRemoval(t *testing.T) {
	in := loadStrengthPosition(t, "judged-4cb170f6-613-s3")
	keep := func(cfg Config, name string) float64 {
		p := NewWithConfig(cfg)
		st := p.newState(in)
		return st.handKeepValue(p.cfg, handCard(t, st, name))
	}
	on := DefaultConfig()
	if g, s := keep(on, "Lightning Greaves"), keep(on, "Swords to Plowshares"); g >= s {
		t.Errorf("Greaves keeps %.2f, Swords %.2f: want the idle Greaves below the removal", g, s)
	}
	off := DefaultConfig()
	off.IdleEquipmentKeep = 0
	if g, s := keep(off, "Lightning Greaves"), keep(off, "Swords to Plowshares"); g <= s {
		t.Errorf("switch off: Greaves keeps %.2f, Swords %.2f; the test no longer shows the difference", g, s)
	}
}

// TestEquipmentKeepsItsPriceWithACreatureToWearIt: with more creatures of
// the bot's than Equipment out, a second Equipment has a creature to go
// on, and keeps its whole keep value.
func TestEquipmentKeepsItsPriceWithACreatureToWearIt(t *testing.T) {
	in := loadStrengthPosition(t, "judged-4cb170f6-613-s3")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	greaves := handCard(t, st, "Lightning Greaves")
	idle := st.handKeepValue(p.cfg, greaves)
	bear := protocol.CardView{InstanceID: "bear", Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Controller: st.me, Owner: st.me}
	elk := bear
	elk.InstanceID = "elk"
	st.bf[bear.InstanceID], st.bf[elk.InstanceID] = &bear, &elk
	if worn := st.handKeepValue(p.cfg, greaves); worn <= idle {
		t.Errorf("with two creatures to wear it Greaves keeps %.2f, the same as idle (%.2f)", worn, idle)
	}
}
