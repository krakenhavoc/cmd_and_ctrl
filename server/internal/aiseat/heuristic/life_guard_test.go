package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lifeGuardTable is the bot (seat 0) at `life` in its own main phase,
// four lands untapped, with Counterspell and a 4/4 for four in hand. Seat
// 1 controls Impact Tremors (1 to each opponent per creature entering)
// and has `hand` cards; seats 2 and 3 are out.
func lifeGuardTable(t *testing.T, life, hand int) aiseat.Input {
	t.Helper()
	cards := manaLands(4, 0, 100)
	cards = append(cards, withEnterPayoff(enchantment(cardID(30), 1, "Impact Tremors", "{1}{R}"),
		protocol.CreatureEnterPayoffView{DamageEachOpponent: 1}))
	body := creature(cardID(2), 0, "Ogre", 4, 4)
	body.ManaCost = "{2}{R}{R}"
	opp := newSeat(1, withLife(40))
	if hand > 0 {
		opp = newSeat(1, withHandCount(hand), withLife(40))
	}
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(counterspell(cardID(1)), body), withLife(life)),
			opp,
			newSeat(2, withEliminated()),
			newSeat(3, withEliminated()),
		},
		withBattlefield(cards...), withTurn(30, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, cardID(2), "Cast Ogre"))
}

// #6770 (Config.CounterGuardsLife), judged-6bb72890-1725-s0's shape: at
// 1 life against Impact Tremors, the opponent's next creature kills the
// bot, so Counterspell's mana stays open instead of the 4/4.
func TestCounterspellGuardsLifeAgainstEnterDamage(t *testing.T) {
	in := lifeGuardTable(t, 1, 3)
	off := heuristic.DefaultConfig()
	off.CounterGuardsLife = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Cast Ogre" {
		t.Fatalf("without the guard the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.Contains(d.Reason, "Counterspell") {
		t.Errorf("chose %q (%q), want Counterspell's mana held up", got, d.Reason)
	}
}

// At 2 life Impact Tremors' 1 does not kill: the 4/4 is cast.
func TestCounterspellGuardsLifeOnlyWhenItKills(t *testing.T) {
	in := lifeGuardTable(t, 2, 3)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Ogre" {
		t.Errorf("chose %q at 2 life, want the 4/4 cast", got)
	}
}

// An opponent with no cards casts no creature: the 4/4 is cast.
func TestCounterspellGuardsLifeNotAgainstAnEmptyHand(t *testing.T) {
	in := lifeGuardTable(t, 1, 0)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Ogre" {
		t.Errorf("chose %q against an empty hand, want the 4/4 cast", got)
	}
}

func TestCounterGuardsLifeIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().CounterGuardsLife || !heuristic.DefaultConfig().CounterGuardsLife {
		t.Error("CounterGuardsLife: want on in DefaultConfig and off in BaselineConfig")
	}
}
