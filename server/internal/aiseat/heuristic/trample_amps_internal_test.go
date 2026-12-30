package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #10229: a trampler assigns lethal damage to its blockers before any
// amplifier doubles what it deals (the reading toughAbsorb cites), so a
// doubler doubles the overflow, not the power less the blocker's
// toughness. Seed 35810309, turn 30 (round 8), otc table: Gonti, Canny
// Acquisitor 5/5 trample under its controller's Angrath's Marauders was
// read as 10 into Rumbleweed 8/8, 2 through; it assigns 5, all of it
// lethal to the 8/8, and 0 connects.
func TestTrampleOverflowIsDoubledNotThePower(t *testing.T) {
	marauders := protocol.CardView{InstanceID: "m", Controller: "me", Power: 6, Toughness: 6,
		TypeLine: "Creature — Human Pirate", Tapped: true,
		Purpose: &protocol.PurposeView{DamageBonus: &protocol.DamageBonusView{Times: 2}}}
	gonti := protocol.CardView{InstanceID: "g", Controller: "me", Power: 5, Toughness: 5,
		TypeLine: "Legendary Creature — Aetherborn Rogue", Abilities: []string{"trample"}}
	hydra := protocol.CardView{InstanceID: "h", Controller: "me", Power: 7, Toughness: 7,
		TypeLine: "Creature — Hydra", Abilities: []string{"trample"}}
	weed := protocol.CardView{InstanceID: "w", Controller: "opp", Power: 8, Toughness: 8,
		TypeLine: "Creature — Plant Elemental", Abilities: []string{"reach", "trample", "vigilance"}}
	bear := protocol.CardView{InstanceID: "b", Controller: "opp", Power: 2, Toughness: 2, TypeLine: "Creature — Bear"}
	view := &protocol.GameView{Seats: []protocol.PlayerView{{ID: "me", Life: 40}, {ID: "opp", Life: 17}}}
	view.Battlefield.Cards = []protocol.CardView{marauders, gonti, hydra, weed, bear}
	cards := view.Battlefield.Cards
	for _, c := range []struct {
		name      string
		on        bool
		attackers []*protocol.CardView
		blockers  []*protocol.CardView
		want      int
	}{
		{"a 5/5 trampler into an 8/8 connects for nothing", true, []*protocol.CardView{&cards[1]}, []*protocol.CardView{&cards[3]}, 0},
		{"switch off: read as 10 less 8", false, []*protocol.CardView{&cards[1]}, []*protocol.CardView{&cards[3]}, 2},
		{"a 7/7 trampler past a 2/2 connects for 5, doubled", true, []*protocol.CardView{&cards[2]}, []*protocol.CardView{&cards[4]}, 10},
		{"unblocked, doubled in full", true, []*protocol.CardView{&cards[1]}, nil, 10},
	} {
		st := &state{me: "me", view: view, damageAmps: true, trampleAmpAbsorb: c.on}
		if got := lethalCombat(st, "opp", c.attackers, c.blockers); got != c.want {
			t.Errorf("%s: %d through, want %d", c.name, got, c.want)
		}
	}
}
