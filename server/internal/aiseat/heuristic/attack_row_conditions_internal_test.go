package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// A row fires for the first attacker that meets its condition: once for
// each player on a you_attack_player row, once a combat on a you_attack
// row with a power floor (#7638).
func TestConditionalRowFiresOncePerPlayer(t *testing.T) {
	big := protocol.CardView{InstanceID: "big", Controller: "me", TypeLine: "Creature", Power: 5, Toughness: 5, AttackingTarget: "a"}
	small := protocol.CardView{InstanceID: "small", Controller: "me", TypeLine: "Creature", Power: 1, Toughness: 1, AttackingTarget: "b"}
	next := protocol.CardView{InstanceID: "next", Controller: "me", TypeLine: "Creature", Power: 4, Toughness: 4}
	work := &protocol.PurposeView{Fires: "you_attack_player", AttackerMinPower: 4, Draws: 1}
	src := protocol.CardView{InstanceID: "w", Controller: "me", TypeLine: "Enchantment",
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "draw a card", Purpose: work}}}
	v := &protocol.GameView{Battlefield: protocol.ZoneView{Cards: []protocol.CardView{big, small, next, src}}}
	st := &state{me: "me", view: v, evals: map[string]*SeatEval{"me": {}, "a": {}, "b": {}}}
	p := &Policy{cfg: DefaultConfig()}
	explorer := &protocol.PurposeView{Fires: "you_attack_player", Tokens: 1}
	jolene := &protocol.PurposeView{Fires: "you_attack", AttackerMinPower: 4, Tokens: 1}
	for _, c := range []struct {
		name, target string
		pp           *protocol.PurposeView
		want         bool
	}{
		{"a second big creature at the same player", "a", work, false},
		{"a big creature beside a small one", "b", work, true},
		{"a planeswalker", "walker", work, false},
		{"any creature, at a player already attacked", "b", explorer, false},
		{"a floor with no player, already met", "b", jolene, false},
	} {
		if got := p.conditionalRowFires(st, c.pp, &next, c.target); got != c.want {
			t.Errorf("%s: fires %v, want %v", c.name, got, c.want)
		}
	}
	// big's card is still to come, so next makes it two.
	if got := p.conditionalRowDraws(st, &next, "b"); got != 2 {
		t.Errorf("at a second player: %d draws, want 2", got)
	}
	if got := p.conditionalRowDraws(st, &next, "a"); got != 0 {
		t.Errorf("at the same player: %d draws, want 0", got)
	}
	v.Battlefield.Cards[0].AttackingTarget = ""
	if !p.conditionalRowFires(st, jolene, &next, "b") {
		t.Error("only a small creature attacks: the floor's first big attacker fires it")
	}
}

// The damage a self-attack row counts reaches the kill check, and only
// the controller's permanents of the type count (#7638).
func TestCountedAttackDamage(t *testing.T) {
	dain := protocol.CardView{InstanceID: "d", Controller: "me", TypeLine: "Legendary Creature — Dwarf Noble", Power: 3, Toughness: 3,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "self_attacks", DamageEachOpponentPerType: "dwarf"}}}}
	cards := []protocol.CardView{dain,
		{InstanceID: "x", Controller: "me", TypeLine: "Creature — Dwarf"},
		{InstanceID: "y", Controller: "me", TypeLine: "Creature — Elf"},
		{InstanceID: "z", Controller: "them", TypeLine: "Creature — Dwarf"}}
	v := &protocol.GameView{Battlefield: protocol.ZoneView{Cards: cards}}
	st := &state{me: "me", myTurn: true, selfAttackDamage: true, attackCountedDamage: true, step: "precombat_main", view: v,
		bf: map[string]*protocol.CardView{}, stack: map[string]*protocol.CardView{}}
	if got := selfAttackDamage(st, []*protocol.CardView{&cards[0]}, nil); got != 2 {
		t.Errorf("Dáin and another Dwarf: %d, want 2", got)
	}
	st.attackCountedDamage = false
	if got := selfAttackDamage(st, []*protocol.CardView{&cards[0]}, nil); got != 0 {
		t.Errorf("switch off: %d, want 0", got)
	}
}
