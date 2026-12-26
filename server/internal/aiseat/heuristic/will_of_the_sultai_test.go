package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// will_of_the_sultai_test.go is #8447: Will of the Sultai's "Put X
// +1/+1 counters on target creature, where X is the number of lands you
// control. It gains trample until end of turn." declares its pick a
// benefit, so the bot aims it at its own creature, not an opponent's as
// removal.

// willOfTheSultaiCounting is the card; its counters entry names the
// permanents X counts (#8447's CountersPerControlled) when counted is set.
func willOfTheSultaiCounting(id string, declared bool, counted string) protocol.CardView {
	c := spell(id, 0, "Will of the Sultai", "{4}{G}")
	c.TypeLine = "Sorcery"
	c.Modes = &protocol.ModeSpecView{Min: 1, Max: 2, Options: []protocol.ModeOptionView{
		{Label: "Target player mills three cards. Return all land cards from your graveyard to the battlefield tapped."},
		{Label: "Put X +1/+1 counters on target creature, where X is the number of lands you control. It gains trample until end of turn."},
	}}
	if declared {
		targets := []protocol.TargetPurposeView{{Slot: 0,
			UntilEndOfTurn: "benefit", Lasting: "benefit", CountersPerControlled: counted, Pump: &protocol.PumpView{Keywords: []string{"trample"}}}}
		c.Modes.Options[1].Purpose = &protocol.PurposeView{Targets: &targets}
	}
	return c
}

// judged89's seed 8909207, round 14, cut down: the bot's Hakbal (4/4)
// against heuristic3's Demolisher Spawn (7/7), seven lands.
func TestWillOfTheSultaisCountersGoOnTheBotsOwnCreature(t *testing.T) {
	for _, declared := range []bool{false, true} {
		in := willBoard(t, declared)
		theirs, mine := rankValue(t, heuristic.New(), in, willTheirs), rankValue(t, heuristic.New(), in, willMine)
		got := chose(t, in, decide(t, heuristic.New(), in))
		// The X is counted at resolution, so the counters declare no
		// amount and the benefit is a floor: the bot may pass, but it
		// never puts them on the Spawn.
		if declared && (theirs >= mine || got == willTheirs) {
			t.Errorf("declared: the Spawn pick is %.2f, Hakbal %.2f, and the bot chose %q; want the Spawn below Hakbal and never chosen", theirs, mine, got)
		}
		if !declared && theirs <= mine {
			t.Errorf("undeclared: the Spawn pick is %.2f and Hakbal %.2f; the test no longer shows the difference", theirs, mine)
		}
	}
}

const willTheirs, willMine = "Will on the Spawn", "Will on Hakbal"

func willBoard(t *testing.T, declared bool) aiseat.Input {
	t.Helper()
	return willBoardCounting(t, declared, "")
}

func willBoardCounting(t *testing.T, declared bool, counted string) aiseat.Input {
	t.Helper()
	hakbal := creature(cardID(1), 0, "Hakbal of the Surging Soul", 4, 4)
	spawn := creature(cardID(2), 3, "Demolisher Spawn", 7, 7, keywords("trample", "haste"))
	id := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(19), withHand(willOfTheSultaiCounting(id, declared, counted))), newSeat(1, withEliminated()), newSeat(2, withEliminated()), newSeat(3, withLife(5))},
		withBattlefield(append([]protocol.CardView{hakbal, spawn}, manaLands(7, 0, 100)...)...),
		withTurn(14, 0, "precombat_main"),
	)
	return input(0, v, passMove(0),
		bulletCast(t, id, willTheirs, []int{1}, bulletPick("card", spawn.InstanceID, 0)),
		bulletCast(t, id, willMine, []int{1}, bulletPick("card", hakbal.InstanceID, 0)))
}

// #8447's part left: with the X declared as one counter per land, the bot
// on seven lands puts seven counters on its own Hakbal, where the floor
// price passed. Off, it passes as before.
func TestWillOfTheSultaisCountedCountersAreCast(t *testing.T) {
	in := willBoardCounting(t, true, "land")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != willMine {
		t.Errorf("chose %q; want the seven counters on Hakbal", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceCountedCounters = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got == willMine {
		t.Errorf("switch off: chose %q; want the floor price, which does not cast it", got)
	}
	if theirs, mine := rankValue(t, heuristic.New(), in, willTheirs), rankValue(t, heuristic.New(), in, willMine); theirs >= mine {
		t.Errorf("the Spawn pick is %.2f and Hakbal %.2f; want the Spawn below", theirs, mine)
	}
}
