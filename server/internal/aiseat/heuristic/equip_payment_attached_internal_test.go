package heuristic

import (
	"context"
	"strings"
	"testing"
)

// TestEquipPaidWithTheEquippedTreasureIsIdle pins #7938's
// judged-7d858831-1571-s3: every land tapped, an untapped Treasure on
// Admiral Brass and a tapped one unattached. Equipping the tapped one
// pays {1} by sacrificing the one on Brass, so the bot passes.
func TestEquipPaidWithTheEquippedTreasureIsIdle(t *testing.T) {
	in := loadStrengthPosition(t, "judged-7d858831-1571-s3")
	pick := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	if got := pick(DefaultConfig()); got != "Pass priority" {
		t.Errorf("switch on: %q, want Pass priority", got)
	}
	off := DefaultConfig()
	off.EquipKeepsAttachedTreasure = false
	if got := pick(off); !strings.HasPrefix(got, "Treasure: Equip Pirate {1}") {
		t.Errorf("switch off: %q, want the old equip (the test no longer shows the difference)", got)
	}
}

// TestEquipWithSpareManaIsNotIdle: the guard. An untapped land that pays
// the {1} leaves the attached Treasure alone, and the equip keeps its
// price.
func TestEquipWithSpareManaIsNotIdle(t *testing.T) {
	in := loadStrengthPosition(t, "judged-7d858831-1571-s3")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	var treasure, land string
	for id, c := range st.bf {
		if c.Controller != st.me {
			continue
		}
		switch {
		case c.Name == "Treasure" && c.Tapped:
			treasure = id
		case c.Name == "Swamp" && land == "":
			land = id
		}
	}
	if treasure == "" || land == "" {
		t.Fatal("position changed: no tapped Treasure or Swamp")
	}
	var idx = -1
	for i, m := range in.Moves {
		if strings.HasPrefix(m.Label, "Treasure: Equip Pirate {1} targeting Admiral Brass") && strings.Contains(string(m.Params), treasure) {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("position changed: no equip of the tapped Treasure")
	}
	m := in.Moves[idx]
	cp := decode[activateParams](m.Params)
	if !p.equipCracksAttached(st, st.bf[treasure], cp, m) {
		t.Fatal("all lands tapped: the equip should crack the attached Treasure")
	}
	st.bf[land].Tapped = false
	if p.equipCracksAttached(st, st.bf[treasure], cp, m) {
		t.Error("an untapped Swamp pays the {1}: the equip should keep its price")
	}
}
