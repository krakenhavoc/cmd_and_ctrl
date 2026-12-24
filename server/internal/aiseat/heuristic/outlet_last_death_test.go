package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// outlet_last_death_test.go is #6724's Config.DrainCountsOutletDeath
// (outlet_last_death.go).

func outletNeverDies() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.DrainCountsOutletDeath = false })
}

// outletTable is judged-298702df-1662-s0 cut down: Carrion Feeder and
// Vindictive Vampire ("another creature you control dies": 1 damage to
// each opponent), with Typhoid Rats when withRats, against a last
// opponent at life with blockers. The moves are pass, the Feeder to
// itself (left out when selfOffered is false, "sacrifice another
// creature"), the Vampire and the Rats.
func outletTable(t *testing.T, life int, withRats, selfOffered bool) (protocol.GameView, []legal.Move) {
	t.Helper()
	vampire := creature(cardID(2), 0, "Vindictive Vampire", 2, 3)
	vampire.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to each opponent, gain 1 life",
		Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffOthersOnly: true, DamageEachOpponent: 1, LifeGain: 1}}}
	board := []protocol.CardView{feeder(cardID(1), 0), vampire,
		creature(cardID(20), 1, "Broodmate Tyrant", 5, 5), creature(cardID(21), 1, "Dragon", 5, 5),
		creature(cardID(22), 1, "Beast Whisperer", 2, 3), creature(cardID(23), 1, "Necrogoyf", 8, 4)}
	moves := []legal.Move{passMove(0)}
	if selfOffered {
		moves = append(moves, sacMove(t, 0, cardID(1), "sacrifice Carrion Feeder", cardID(1)))
	}
	moves = append(moves, sacMove(t, 0, cardID(1), "sacrifice Vindictive Vampire", cardID(2)))
	if withRats {
		board = append(board, creature(cardID(3), 0, "Typhoid Rats", 1, 1))
		moves = append(moves, sacMove(t, 0, cardID(1), "sacrifice Typhoid Rats", cardID(3)))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(47)), newSeat(1, withLife(life))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	return v, moves
}

// At 2 the Rats go first and the Feeder last. With the switch off the
// bot sees one drain and passes, as the judged window did.
func TestTheOutletsOwnDeathEndsTheDrain(t *testing.T) {
	v, moves := outletTable(t, 2, true, true)
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if moves[i].Label != "sacrifice Typhoid Rats" || !strings.Contains(why, "drain kill") {
		t.Fatalf("chose %q (%s), want the Rats sacrificed for the drain kill", moves[i].Label, why)
	}
	if i, why := decideOn(t, outletNeverDies(), v, moves...); i != 0 {
		t.Fatalf("switch off chose %q (%s); the test no longer shows the judged window", moves[i].Label, why)
	}
	// The next window: the Rats' trigger has resolved. The Vampire has to
	// be there to see the Feeder die.
	v, moves = outletTable(t, 1, false, true)
	if i, why := decideOn(t, heuristic.New(), v, moves...); moves[i].Label != "sacrifice Carrion Feeder" {
		t.Fatalf("at 1 chose %q (%s), want the Feeder sacrificed to itself", moves[i].Label, why)
	}
}

// One short of the kill, the bot keeps its board: at 3 three creatures
// make only two drains, since the Vampire does not see its own death.
func TestNoOutletDeathShortOfTheKill(t *testing.T) {
	v, moves := outletTable(t, 3, true, true)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("at 3 chose %q (%s), want a pass", moves[i].Label, why)
	}
}

// An outlet that sacrifices only "another creature" cannot end the
// drain with itself.
func TestAnotherCreatureOutletNeverEndsTheDrain(t *testing.T) {
	v, moves := outletTable(t, 2, true, false)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("chose %q (%s), want a pass", moves[i].Label, why)
	}
}

// A last opponent gaining a life for each sacrifice (Carmen) lives: the
// two drains net nothing.
func TestOutletDeathCountsTheOpponentsGain(t *testing.T) {
	v, moves := outletTable(t, 2, true, true)
	for i := range v.Battlefield.Cards {
		if c := &v.Battlefield.Cards[i]; c.Name == "Beast Whisperer" {
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "gain 1 life",
				Purpose: &protocol.PurposeView{Fires: "opponent_sacrifice", LifeGain: 1}}}
		}
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "drain kill") {
		t.Errorf("chose %q (%s), want no drain sacrifice", moves[i].Label, why)
	}
}

// Under Rest in Peace the Feeder is exiled, not put into the graveyard:
// nothing dies, so sacrificing it to itself drains nothing.
func TestNoOutletDeathUnderRestInPeace(t *testing.T) {
	v, moves := outletTable(t, 1, false, true)
	rest := creature(cardID(30), 1, "Rest in Peace", 0, 0)
	rest.TypeLine = "Enchantment"
	rest.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "exile it instead",
		StopsDeaths: &protocol.DeathStopView{Whose: "all"}}}
	v.Battlefield.Cards = append(v.Battlefield.Cards, rest)
	if i, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "drain kill") {
		t.Errorf("chose %q (%s), want no drain sacrifice", moves[i].Label, why)
	}
}
