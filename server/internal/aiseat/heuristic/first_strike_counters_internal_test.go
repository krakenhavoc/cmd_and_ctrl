package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// dranaBoard is judged18's judged-dc8e04b7-1840-s2 swing: Drana (4/5,
// flying, first strike, her hit declared), Olivia (5/5 flier), two 5/5s
// and a 4/4 at a seat on 14 whose only untapped creatures are a 2/2 and
// a 1/1 lifelinker.
func dranaBoard() (st *state, attackers, blockers []*protocol.CardView) {
	drana := protocol.CardView{InstanceID: "drana", Name: "Drana, Liberator of Malakir", Controller: "me", TypeLine: "Legendary Creature — Vampire Ally",
		Power: 4, Toughness: 5, Abilities: []string{"flying", "first strike"},
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "combat_damage_to_player", AttackerCounters: 1}}}}
	olivia := protocol.CardView{InstanceID: "olivia", Controller: "me", TypeLine: "Legendary Creature — Vampire", Power: 5, Toughness: 5, Abilities: []string{"flying", "lifelink"}}
	grave := protocol.CardView{InstanceID: "grave", Controller: "me", TypeLine: "Creature — Elemental", Power: 5, Toughness: 3}
	beast := protocol.CardView{InstanceID: "beast", Controller: "me", TypeLine: "Token Creature — Beast", Power: 5, Toughness: 5, IsToken: true}
	cactus := protocol.CardView{InstanceID: "cactus", Controller: "me", TypeLine: "Land Creature — Plant", Power: 4, Toughness: 4, Abilities: []string{"reach"}}
	mavren := protocol.CardView{InstanceID: "mavren", Controller: "opp", TypeLine: "Legendary Creature — Vampire", Power: 2, Toughness: 2}
	vamp := protocol.CardView{InstanceID: "vamp", Controller: "opp", TypeLine: "Token Creature — Vampire", Power: 1, Toughness: 1, IsToken: true, Abilities: []string{"lifelink"}}
	v := &protocol.GameView{Battlefield: protocol.ZoneView{Cards: []protocol.CardView{drana, olivia, grave, beast, cactus, mavren, vamp}}}
	st = &state{me: "me", myTurn: true, firstStrikeHitCounters: true, step: "precombat_main", view: v,
		bf: map[string]*protocol.CardView{}, stack: map[string]*protocol.CardView{}}
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		st.bf[c.InstanceID] = c
		if c.Controller == "me" {
			attackers = append(attackers, c)
		} else {
			blockers = append(blockers, c)
		}
	}
	return st, attackers, blockers
}

// Drana's sure first-strike hit puts a counter on each attacker that
// deals regular damage, and the all-in becomes lethal on the seat at
// 14; with the switch off it reads 4 short.
func TestDranasHitGrowsTheSwing(t *testing.T) {
	st, attackers, blockers := dranaBoard()
	got := firstStrikeHitCountered(st, "opp", attackers, blockers)
	want := map[string]int{"drana": 4, "olivia": 6, "grave": 6, "beast": 6, "cactus": 5}
	for _, a := range got {
		if a.Power != want[a.InstanceID] {
			t.Errorf("%s at %d power, want %d", a.InstanceID, a.Power, want[a.InstanceID])
		}
	}
	if attackers[1].Power != 5 {
		t.Errorf("the view's Olivia changed to %d power", attackers[1].Power)
	}
	if dmg := lethalCombatWith(st, "opp", attackers, blockers, nil); dmg < 14 {
		t.Errorf("with the switch on the all-in deals %d to the seat on 14, want lethal", dmg)
	}
	st.firstStrikeHitCounters = false
	if dmg := lethalCombatWith(st, "opp", attackers, blockers, nil); dmg >= 14 {
		t.Errorf("with the switch off the all-in deals %d, want short of 14", dmg)
	}
}

// The counters are not counted when a blocker can stop Drana's hit, once
// the attack is declared, or for an opponent's swing.
func TestDranasHitOnlyWhenSure(t *testing.T) {
	st, attackers, blockers := dranaBoard()
	flier := &protocol.CardView{InstanceID: "bird", Controller: "opp", TypeLine: "Creature — Bird", Power: 1, Toughness: 1, Abilities: []string{"flying"}}
	if got := firstStrikeHitCountered(st, "opp", attackers, append(blockers, flier)); got[1].Power != 5 {
		t.Errorf("a flier can block Drana: Olivia at %d, want 5", got[1].Power)
	}
	st.step = "declare_blockers"
	if got := firstStrikeHitCountered(st, "opp", attackers, blockers); got[1].Power != 5 {
		t.Errorf("attack already declared: Olivia at %d, want 5", got[1].Power)
	}
	st.step = "precombat_main"
	st.me = "opp"
	if got := firstStrikeHitCountered(st, "me", attackers, blockers); got[1].Power != 5 {
		t.Errorf("an opponent's swing: Olivia at %d, want 5", got[1].Power)
	}
}
