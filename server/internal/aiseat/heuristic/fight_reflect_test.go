package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fight_reflect_test.go is Config.FightReflectsDamage (#7892, #3615
// data71): Brash Taunter's fight is worth the damage it pays back.

const taunterRow = "{2}{R}, {T}: This creature fights another target creature."

func brashTaunter(id string) protocol.CardView {
	c := creature(id, 0, "Brash Taunter", 1, 1)
	c.Abilities = []string{"indestructible"}
	c.AbilityRows = []protocol.AbilityRowView{
		{Kind: "triggered", Label: "It deals that much damage to target opponent", DamagedPayoff: true},
		{Kind: "activated", Label: taunterRow},
	}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: taunterRow, TapCost: true, ManaCost: "{2}{R}"}}
	return c
}

func taunterFight(t *testing.T, src, victim, victimName string) legal.Move {
	return activateMove(t, 0, src, "Brash Taunter: "+taunterRow+" targeting "+victimName, nil,
		map[string]string{"kind": "card", "id": victim})
}

// taunterBoard is data71's seed 7100004, round 7 (seq 1202), cut down:
// the bot at 19 with Brash Taunter, its own Demon of Fate's Design 6/6
// and three lands, against an opponent at 31 with a Tarmogoyf 6/7. The
// only moves are a pass and the fight at the one creature named.
func taunterBoard(t *testing.T, own bool) func(*heuristic.Policy) string {
	t.Helper()
	taunter := brashTaunter(cardID(1))
	demon := creature(cardID(2), 0, "Demon of Fate's Design", 6, 6)
	goyf := creature(cardID(3), 1, "Tarmogoyf", 6, 7)
	victim := goyf
	if own {
		victim = demon
	}
	cards := append([]protocol.CardView{taunter, demon, goyf}, manaLands(3, 0, 100)...)
	in := input(0, newView([]protocol.PlayerView{newSeat(0, withLife(19)), newSeat(1, withLife(31))},
		withBattlefield(cards...), withTurn(7, 0, "postcombat_main")),
		passMove(0),
		taunterFight(t, taunter.InstanceID, victim.InstanceID, victim.Name),
	)
	return func(p *heuristic.Policy) string { return chose(t, in, decide(t, p, in)) }
}

var taunterOff = func(c *heuristic.Config) { c.FightReflectsDamage = false }

// The fight at the bot's own 6/6 deals 6 to the opponent and costs the
// Demon one damage, so it is taken. Off, it is a fight between two of the
// bot's own creatures with no payoff, and the bot passes.
func TestBrashTaunterFightsItsOwnBigCreature(t *testing.T) {
	play := taunterBoard(t, true)
	if got := play(heuristic.New()); got == "Pass priority" {
		t.Errorf("the heuristic passed on a fight that deals 6 to an opponent")
	}
	if got := play(withConfig(taunterOff)); got != "Pass priority" {
		t.Errorf("with FightReflectsDamage off the heuristic chose %q; the test shows nothing", got)
	}
}

// The fight at an opponent's Tarmogoyf kills nothing, but the indestructible
// Taunter takes 6 and deals 6. Off, it is priced by its kills alone.
func TestBrashTaunterFightsAnOpponentsCreatureItCannotKill(t *testing.T) {
	play := taunterBoard(t, false)
	if got := play(heuristic.New()); got == "Pass priority" {
		t.Errorf("the heuristic passed on a fight that deals 6 to an opponent")
	}
	if got := play(withConfig(taunterOff)); got != "Pass priority" {
		t.Errorf("with FightReflectsDamage off the heuristic chose %q; the test shows nothing", got)
	}
}

// A fighter with no payoff row is untouched: Wayta-style pricing still
// passes a fight that kills nothing.
func TestFightReflectsDamageNeedsThePayoffRow(t *testing.T) {
	taunter := brashTaunter(cardID(1))
	taunter.AbilityRows = taunter.AbilityRows[1:]
	goyf := creature(cardID(3), 1, "Tarmogoyf", 6, 7)
	cards := append([]protocol.CardView{taunter, goyf}, manaLands(3, 0, 100)...)
	in := input(0, newView([]protocol.PlayerView{newSeat(0, withLife(19)), newSeat(1, withLife(31))},
		withBattlefield(cards...), withTurn(7, 0, "postcombat_main")),
		passMove(0),
		taunterFight(t, taunter.InstanceID, goyf.InstanceID, goyf.Name),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q with no payoff row, want to pass", got)
	}
}
