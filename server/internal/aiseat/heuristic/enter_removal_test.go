package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enter_removal_test.go is #7040's Config.PriceEnterRemoval
// (enter_removal.go). Each test fails with the switch off.

func noEnterRemoval() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceEnterRemoval = false
	return heuristic.NewWithConfig(cfg)
}

// opposingThreats is a 5/5 flier for each of seats 1–3.
func opposingThreats() []protocol.CardView {
	return []protocol.CardView{
		creature(cardID(60), 1, "Dragon", 5, 5, keywords("flying")),
		creature(cardID(61), 2, "Dragon", 5, 5, keywords("flying")),
		creature(cardID(62), 3, "Dragon", 5, 5, keywords("flying")),
	}
}

// Ravenous Chupacabra's cast is priced with the creature its trigger
// destroys, and only when there is one.
func TestEntersRemovalIsInTheCastPrice(t *testing.T) {
	chupa := creature(cardID(30), 0, "Ravenous Chupacabra", 2, 2, func(c *protocol.CardView) {
		c.ManaCost = "{2}{B}{B}"
		c.Purpose = &protocol.PurposeView{EntersRemovesCreature: 1}
	})
	const label = "Cast Ravenous Chupacabra"
	board := func(opp ...protocol.CardView) castBoard {
		v := newView([]protocol.PlayerView{newSeat(0, withHand(chupa)), newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(append(swamps(4, 40), opp...)...), withTurn(9, 0, "precombat_main"))
		return castBoard{v: v, moves: []legal.Move{passMove(0), castMove(t, 0, chupa.InstanceID, label)}}
	}
	on, off := heuristic.New(), noEnterRemoval()
	b := board(opposingThreats()...)
	got, flat := valueOf(t, on, b.v, 1, b.moves...), valueOf(t, off, b.v, 1, b.moves...)
	if got <= flat+1 {
		t.Errorf("Chupacabra's cast scored %.2f, %.2f without its removal: want the Dragon's removal on top", got, flat)
	}
	b = board()
	if got, flat := valueOf(t, on, b.v, 1, b.moves...), valueOf(t, off, b.v, 1, b.moves...); !nearly(got, flat) {
		t.Errorf("with no opposing creature the cast scored %.2f, want the old %.2f", got, flat)
	}
}

// Lamentation's encore on a four-seat table: three copies, each
// destroying its own Dragon.
func TestEncoreRemovalIsCountedPerCopy(t *testing.T) {
	lam := graveyardCreature(cardID(1), "Lamentation", 5, 4, "Encore {6}{B}{B}", "{6}{B}{B}", "encore", true)
	lam.ZoneAbilities[0].Purpose.EntersRemovesCreature = 1
	price := func(pol *heuristic.Policy, opp ...protocol.CardView) float64 {
		v := newView([]protocol.PlayerView{newSeat(0, withGraveyard(lam)), newSeat(1, withLife(30)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
			withBattlefield(append(swamps(8, 40), opp...)...), withTurn(9, 0, "postcombat_main"))
		moves := []legal.Move{passMove(0), activateMove(t, 0, lam.InstanceID, "Lamentation: Encore {6}{B}{B}", nil)}
		return valueOf(t, pol, v, 1, moves...)
	}
	// One Dragon makes its seat a runaway leader, and GradeLeaderBoost
	// (#7213) would weigh it above three level seats' Dragons: this test
	// counts removals, so every seat's boost is the flat one.
	flat := heuristic.DefaultConfig()
	flat.GradeLeaderBoost = false
	noEnter := flat
	noEnter.PriceEnterRemoval = false
	on, off := heuristic.NewWithConfig(flat), heuristic.NewWithConfig(noEnter)
	one := opposingThreats()[:1]
	on1, off1 := price(on, one...), price(off, one...)
	on3, off3 := price(on, opposingThreats()...), price(off, opposingThreats()...)
	if on1 <= off1 {
		t.Errorf("encore with one Dragon scored %.2f, %.2f without the removal", on1, off1)
	}
	if on3-off3 <= 2*(on1-off1)+1e-9 {
		t.Errorf("encore removal: one Dragon adds %.2f, three add %.2f; want three removals counted", on1-off1, on3-off3)
	}
}

type castBoard struct {
	v     protocol.GameView
	moves []legal.Move
}
