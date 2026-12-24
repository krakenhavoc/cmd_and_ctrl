package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// victim_steals_test.go — #7810: a kill is worth less by the creature
// the victim's own death steals.

func noVictimSteals() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceVictimSteals = false
	return heuristic.NewWithConfig(cfg)
}

// keiga is Keiga, the Tide Star with its declared dies steal.
func keiga(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Keiga, the Tide Star", 5, 5, keywords("flying"))
	c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: "triggered", Label: "Gain control of target creature", Dies: true,
		Purpose: &protocol.PurposeView{Fires: "self_dies", Steals: true}})
	return c
}

// stealChoice: the bot's main phase with a Murder in hand and a 7/7 of
// its own on the battlefield, and two opposing creatures: victim and
// other.
func stealChoice(t *testing.T, victim, other protocol.CardView) aiseat.Input {
	t.Helper()
	mine := creature(cardID(3), 0, "Demolisher Spawn", 7, 7, keywords("trample", "haste"))
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(25), withHand(mySorceryRemoval(cardID(20)))), newSeat(1, withLife(25)), newSeat(2, withLife(25))},
		withBattlefield(append([]protocol.CardView{victim, other, mine}, manaLands(5, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	)
	return input(0, v, passMove(0),
		castMove(t, 0, cardID(20), "Murder "+victim.Name, cardTarget(victim.InstanceID)),
		castMove(t, 0, cardID(20), "Murder "+other.Name, cardTarget(other.InstanceID)))
}

// Seed 580013, turn 9: Beast Within at Keiga handed seat 2 the bot's
// Demolisher Spawn. With a Nighthawk Scavenger beside it, the kill goes
// at the Nighthawk; without the price it went at Keiga.
func TestKillLeavesKeigaForTheNighthawk(t *testing.T) {
	k := keiga(cardID(1), 1)
	hawk := creature(cardID(2), 2, "Nighthawk Scavenger", 3, 3, keywords("flying"))
	in := stealChoice(t, k, hawk)
	if got := chose(t, in, decide(t, noVictimSteals(), in)); got != "Murder Keiga, the Tide Star" {
		t.Fatalf("without the price chose %q; the test no longer shows the difference", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Murder Nighthawk Scavenger" {
		t.Errorf("chose %q, want the Nighthawk: Keiga's death takes the bot's 7/7", got)
	}
}

// A row that declares no steal costs nothing: the same 5/5 without it is
// still the pick.
func TestKillOfAPlainFiveFiveIsUnchanged(t *testing.T) {
	k := creature(cardID(1), 1, "Keiga, the Tide Star", 5, 5, keywords("flying"))
	hawk := creature(cardID(2), 2, "Nighthawk Scavenger", 3, 3, keywords("flying"))
	in := stealChoice(t, k, hawk)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Murder Keiga, the Tide Star" {
		t.Errorf("chose %q, want Keiga: with no declared steal its kill is priced as before", got)
	}
}
