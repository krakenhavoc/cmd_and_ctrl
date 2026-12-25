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

// TestTreasureEquipmentKeptAfterCombat pins #8115's
// judged-8f655762-1030-s1: after combat, every land tapped, two
// unattached Treasures that Gemcutter Buccaneer makes Equipment. An equip
// of the tapped one is paid by sacrificing the untapped one, so it is
// idle; before combat the same payment buys an attack and keeps its price.
func TestTreasureEquipmentKeptAfterCombat(t *testing.T) {
	in := loadStrengthPosition(t, "judged-8f655762-1030-s1")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	idx := -1
	for i, m := range in.Moves {
		cp := decode[activateParams](m.Params)
		if src := st.bf[cp.SourceCardID]; src != nil && src.Name == "Treasure" && src.Tapped && strings.HasPrefix(m.Label, "Treasure: Equip Pirate {1}") {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatal("position changed: no equip of the tapped Treasure")
	}
	m := in.Moves[idx]
	cp := decode[activateParams](m.Params)
	if !p.equipCracksAttached(st, st.bf[cp.SourceCardID], cp, m) {
		t.Fatal("after combat: the equip should be idle")
	}
	off := DefaultConfig()
	off.EquipKeepsTreasureEquipment = false
	po := NewWithConfig(off)
	if po.equipCracksAttached(po.newState(in), st.bf[cp.SourceCardID], cp, m) {
		t.Error("switch off: the equip should keep its price (#7938's count alone)")
	}
	st.step = "precombat_main"
	if p.equipCracksAttached(st, st.bf[cp.SourceCardID], cp, m) {
		t.Error("before combat: the equip should keep its price")
	}
}
