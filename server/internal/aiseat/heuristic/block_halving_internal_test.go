package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Shredder's hit halves what the combat's damage leaves, rounded up, and
// a block that stops him saves the halving with the damage; a chump that
// a trampler runs over saves only its damage, and the switch off reads
// the damage alone.
func TestHalvingHitsLossAndSaved(t *testing.T) {
	shred := &protocol.CardView{InstanceID: "s", Name: "Shredder, Shadow Master", Controller: "them", TypeLine: "Creature — Human Ninja", Power: 5, Toughness: 5,
		AttackingTarget: "me",
		AbilityRows:     []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "combat_damage_to_player", HalvesLife: true}}}}
	bear := &protocol.CardView{InstanceID: "b", Controller: "them", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, AttackingTarget: "me"}
	omnath := &protocol.CardView{InstanceID: "o", Controller: "me", TypeLine: "Creature — Elemental", Power: 5, Toughness: 5}
	v := &protocol.GameView{Battlefield: protocol.ZoneView{Cards: []protocol.CardView{*shred, *bear, *omnath}}}
	st := &state{me: "me", view: v}
	incoming := map[string]*protocol.CardView{"s": shred, "b": bear}

	p := NewWithConfig(DefaultConfig())
	h := p.halvingHits(st, incoming, 14, 7)
	if got := h.loss(0, 0); got != 11 {
		t.Errorf("14 life, 7 damage, one halving: loses %d, want 11 (14 → 7 → 3)", got)
	}
	if got := h.saved(shred, nil, []*protocol.CardView{omnath}, 5); got != 9 {
		t.Errorf("Omnath stops Shredder: saves %d, want 9 (11 lost against 2)", got)
	}
	if got := h.saved(bear, nil, []*protocol.CardView{omnath}, 2); got != 2 {
		t.Errorf("Omnath on the Bear: saves %d, want 2", got)
	}
	tramp := *shred
	tramp.Abilities = []string{"trample"}
	chump := &protocol.CardView{InstanceID: "c", Controller: "me", TypeLine: "Creature", Power: 1, Toughness: 1}
	if got := h.saved(&tramp, nil, []*protocol.CardView{chump}, 1); got != 1 {
		t.Errorf("a trampling Shredder over a 1/1: saves %d, want 1 (he still connects)", got)
	}

	cfg := DefaultConfig()
	cfg.BlockHalvingHits = false
	off := NewWithConfig(cfg).halvingHits(st, incoming, 14, 7)
	if got := off.loss(0, 0); got != 7 {
		t.Errorf("switch off: loses %d, want 7", got)
	}
	if got := off.saved(shred, nil, []*protocol.CardView{omnath}, 5); got != 5 {
		t.Errorf("switch off: Omnath saves %d, want 5", got)
	}
}
