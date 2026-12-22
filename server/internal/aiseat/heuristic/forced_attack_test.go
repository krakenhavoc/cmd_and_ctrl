package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// forced_attack_test.go pins #7041's Config.PriceForcedAttacks
// (forced_attack.go): Bident of Thassa's forced attack is used before an
// opponent's attack, and not on the bot's own turn.

const bidentLabel = "Bident of Thassa: {1}{U}, {T}: Creatures your opponents control attack this turn if able."

// bident is a seat-0 Bident of Thassa whose row declares its forced
// attack as the view stamps it.
func bident(id string) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: "Bident of Thassa", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Enchantment Artifact", ManaCost: "{2}{U}{U}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Label: "{1}{U}, {T}: Creatures your opponents control attack this turn if able.", ManaCost: "{1}{U}", TapCost: true,
			Purpose: &protocol.PurposeView{Answers: &[]string{"combat_grant"}, ForcesOpponentsAttack: true},
		}},
	}
}

func noForcedAttacks() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceForcedAttacks = false
	return heuristic.NewWithConfig(cfg)
}

func bidentInput(t *testing.T, active int, step string, life int, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	board = append(append(manaLands(2, 0, 90), bident(cardID(1))), board...)
	me := newSeat(0)
	me.Life = life
	v := newView([]protocol.PlayerView{me, newSeat(1), newSeat(2)}, withBattlefield(board...), withTurn(9, active, step))
	return input(0, v, passMove(0), activateMove(t, 0, cardID(1), bidentLabel, &legal.MoveCost{Mana: "{1}{U}"}))
}

// TestBidentWaitsOnItsOwnTurn: on the bot's own turn no opposing
// creature can attack, so the row is below passing. With the switch off
// it keeps the flat price.
func TestBidentWaitsOnItsOwnTurn(t *testing.T) {
	in := bidentInput(t, 0, "precombat_main", 40, creature(cardID(5), 1, "Ogre", 3, 3))
	on := rankValue(t, heuristic.New(), in, bidentLabel)
	off := rankValue(t, noForcedAttacks(), in, bidentLabel)
	if on >= 0 || off <= on {
		t.Errorf("Bident priced %.2f on, %.2f off on its own turn; want it below passing with the switch on", on, off)
	}
	if d := decide(t, heuristic.New(), in); d.Index != 0 {
		t.Errorf("chose %q (%s), want pass", chose(t, in, d), d.Reason)
	}
}

// TestBidentForcesTheActiveOpponentsAttack: seat 1's beginning of
// combat, two untapped 4/4s that can attack. Each one forced to attack
// is tapped for the bot's turn, so the row is worth more than the flat
// price.
func TestBidentForcesTheActiveOpponentsAttack(t *testing.T) {
	in := bidentInput(t, 1, "begin_combat", 40,
		creature(cardID(5), 1, "Ogre", 4, 4), creature(cardID(6), 1, "Troll", 4, 4))
	on := rankValue(t, heuristic.New(), in, bidentLabel)
	off := rankValue(t, noForcedAttacks(), in, bidentLabel)
	if on <= off {
		t.Errorf("Bident priced %.2f on, %.2f off before seat 1's attack; want the tapped blockers over the flat price", on, off)
	}
}

// TestBidentDeclinesALethalForcedAttack: the same attackers with the bot
// at 8 life. They could all come at it, so it does not force them.
func TestBidentDeclinesALethalForcedAttack(t *testing.T) {
	in := bidentInput(t, 1, "begin_combat", 8,
		creature(cardID(5), 1, "Ogre", 4, 4), creature(cardID(6), 1, "Troll", 4, 4))
	if on := rankValue(t, heuristic.New(), in, bidentLabel); on >= 0 {
		t.Errorf("Bident priced %.2f with 8 power able to reach the bot at 8; want below passing", on)
	}
}

// TestBidentWaitsAfterAttackers: once seat 1's attackers are declared
// the requirement changes nothing.
func TestBidentWaitsAfterAttackers(t *testing.T) {
	in := bidentInput(t, 1, "declare_blockers", 40, creature(cardID(5), 1, "Ogre", 4, 4))
	if on := rankValue(t, heuristic.New(), in, bidentLabel); on >= 0 {
		t.Errorf("Bident priced %.2f after attackers; want below passing", on)
	}
}
