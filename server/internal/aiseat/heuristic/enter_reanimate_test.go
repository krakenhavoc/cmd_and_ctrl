package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enter_reanimate_test.go pins Config.PriceEnterReanimation (#7900,
// enter_reanimate.go): an enters trigger that returns a creature card
// from the bot's graveyard is priced with the best return there, less
// the life it costs.

const castDelver = "Cast Phyrexian Delver"

// delverWindow is bot66's seed 6600302 T9, cut down: Phyrexian Delver
// in hand, the bot at `life`, the given graveyard.
func delverWindow(t *testing.T, life int, yard ...protocol.CardView) aiseat.Input {
	t.Helper()
	id := cardID(20)
	delver := creature(id, 0, "Phyrexian Delver", 3, 2)
	delver.ManaCost = "{3}{B}{B}"
	delver.Purpose = &protocol.PurposeView{EntersReanimates: "creature", EntersReanimatesLosesLife: true}
	me := newSeat(0, withHand(delver), withGraveyard(yard...))
	me.Life = life
	v := newView(
		[]protocol.PlayerView{me, newSeat(1)},
		withBattlefield(manaLands(5, 0, 100)...),
		withTurn(9, 0, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, id, castDelver))
}

func noEnterReanimation() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceEnterReanimation = false
	return heuristic.NewWithConfig(cfg)
}

func merchant() protocol.CardView {
	return graveyardCardView(cardID(31), 0, "Gray Merchant of Asphodel", "Creature — Zombie", "{3}{B}{B}", withPT(2, 4))
}

func withPT(p, t int) cardOpt {
	return func(c *protocol.CardView) { c.Power, c.Toughness = p, t }
}

// A creature card to return makes the cast worth more than the body.
func TestEnterReanimationPricesTheBestReturn(t *testing.T) {
	in := delverWindow(t, 30, merchant())
	if on, off := rankValue(t, heuristic.New(), in, castDelver), rankValue(t, noEnterReanimation(), in, castDelver); on <= off {
		t.Errorf("Delver over Gray Merchant at 30 life is %.2f, %.2f with the switch off: want the return added", on, off)
	}
}

// An empty graveyard, or one with only spells in it, adds nothing.
func TestEnterReanimationWithNothingToReturn(t *testing.T) {
	in := delverWindow(t, 30, graveyardCardView(cardID(32), 0, "Doom Blade", "Instant", "{1}{B}"))
	if on, off := rankValue(t, heuristic.New(), in, castDelver), rankValue(t, noEnterReanimation(), in, castDelver); !nearly(on, off) {
		t.Errorf("Delver with no creature card to return is %.2f, want %.2f as before", on, off)
	}
}

// A return whose life would put the bot below the floor is no pick, and
// a dear one at low life is worth less than at high life.
func TestEnterReanimationChargesTheLife(t *testing.T) {
	low := delverWindow(t, 5, merchant())
	if on, off := rankValue(t, heuristic.New(), low, castDelver), rankValue(t, noEnterReanimation(), low, castDelver); !nearly(on, off) {
		t.Errorf("Delver at 5 life over a five-mana return is %.2f, want %.2f: that return kills it", on, off)
	}
	high := delverWindow(t, 30, merchant())
	mid := delverWindow(t, 9, merchant())
	if h, m := rankValue(t, heuristic.New(), high, castDelver), rankValue(t, heuristic.New(), mid, castDelver); m >= h {
		t.Errorf("Delver over a five-mana return is %.2f at 9 life and %.2f at 30: the life must cost more at 9", m, h)
	}
}
