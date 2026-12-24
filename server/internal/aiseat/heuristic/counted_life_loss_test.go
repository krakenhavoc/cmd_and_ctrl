package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counted_life_loss_test.go is #7584: a drain counted from the board is
// priced by the count.

const spiderDrain = "{6}{B}: Target opponent loses 1 life for each Spider you control."

type spiderTable struct {
	lands   int
	spiders int // beside Ishkanah
	life    int // the opponent's; 0 for 40
}

// input is the bot's first main phase, stack empty: Ishkanah, some Swamps,
// and the drain on offer beside the pass (judged-67550432-1270-s1 in small).
func (d spiderTable) input(t *testing.T) aiseat.Input {
	t.Helper()
	ish := creature(cardID(1), 0, "Ishkanah, Grafwidow", 3, 5)
	ish.TypeLine = "Legendary Creature — Spider"
	ish.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: spiderDrain, ManaCost: "{6}{B}", TargetMode: "player",
		Purpose: targetEntries(protocol.TargetPurposeView{Slot: 0, LifeLossPerControlled: "spider"}),
	}}
	board := append([]protocol.CardView{ish}, swamps(d.lands, 100)...)
	for i := range d.spiders {
		s := creature(cardID(50+i), 0, "Spider", 1, 2)
		s.TypeLine = "Token Creature — Spider"
		board = append(board, s)
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(board...), withTurn(7, 0, "precombat_main"))
	if d.life > 0 {
		v.Seats[1].Life = d.life
	}
	return input(0, v, passMove(0), activateMove(t, 0, ish.InstanceID, spiderDrain, &legal.MoveCost{Mana: "{6}{B}"}, playerTarget(1)))
}

// The drain is worth the life it takes: more with more Spiders, less than
// the flat price with one, and unread with the switch off.
func TestCountedLifeLossIsPricedByTheCount(t *testing.T) {
	flat := withConfig(func(c *heuristic.Config) { c.PriceCountedLifeLoss = false })
	price := func(pol *heuristic.Policy, spiders, life int) float64 {
		return rankValue(t, pol, spiderTable{lands: 7, spiders: spiders, life: life}.input(t), spiderDrain)
	}
	one, six := price(heuristic.New(), 0, 0), price(heuristic.New(), 5, 0)
	if !(one < six && one < price(flat, 0, 0)) {
		t.Errorf("one Spider %.2f, six %.2f, flat %.2f; want one below both", one, six, price(flat, 0, 0))
	}
	if a, b := price(flat, 0, 0), price(flat, 5, 0); a != b {
		t.Errorf("switch off: one Spider %.2f, six %.2f; want one price", a, b)
	}
	in := spiderTable{lands: 7}.input(t)
	if got := chose(t, in, decide(t, flat, in)); got != spiderDrain {
		t.Fatalf("with the switch off it chose %q; the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("one Spider in the first main phase chose %q; want no seven mana for 1 life", got)
	}
	in = spiderTable{lands: 7, spiders: 5, life: 6}.input(t)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != spiderDrain {
		t.Errorf("a drain for the last 6 life chose %q", got)
	}
}

func TestBaselineLeavesCountedLifeLossOff(t *testing.T) {
	if heuristic.BaselineConfig().PriceCountedLifeLoss || !heuristic.DefaultConfig().PriceCountedLifeLoss {
		t.Error("PriceCountedLifeLoss: want on by default and off in the baseline")
	}
}
