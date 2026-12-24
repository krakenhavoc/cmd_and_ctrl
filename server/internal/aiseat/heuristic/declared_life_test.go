package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// declared_life_test.go is #7117's Config.DeclaredRowsPayLife
// (declared_life.go).

const staffDraw = "Staff of Compleation: {T}, Pay 4 life: Draw a card."

func lifeProxyStack() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.DeclaredRowsPayLife = false })
}

// staffTable is the bot's main phase at `life` with Staff of Compleation,
// against the given creatures of one opponent.
func staffTable(t *testing.T, life int, theirs ...protocol.CardView) aiseat.Input {
	t.Helper()
	staff := protocol.CardView{
		InstanceID: cardID(1), Name: "Staff of Compleation", TypeLine: "Artifact", ManaCost: "{3}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Label: "{T}, Pay 4 life: Draw a card.", LifeCost: 4, TapCost: true,
			Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, Draws: 1},
		}},
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1), newSeat(2)},
		withBattlefield(append(theirs, staff)...), withTurn(9, 0, "postcombat_main"))
	return input(0, v, passMove(0), activateMove(t, 0, cardID(1), staffDraw, payLife(4)))
}

// 54508 A, T9: at 24 life facing about 37 power the bot paid 4 for a
// card, and died with 8 points too few.
func TestDeclaredDrawIsNotPaidForUnderALethalBoard(t *testing.T) {
	in := staffTable(t, 24,
		creature(cardID(10), 1, "Artisan of Kozilek", 10, 9), creature(cardID(11), 1, "Tarmogoyf", 7, 8),
		creature(cardID(12), 1, "Tarmogoyf", 7, 8), creature(cardID(13), 1, "Hellkite", 7, 7, keywords("flying")))
	if got := chose(t, in, decide(t, lifeProxyStack(), in)); got != staffDraw {
		t.Fatalf("with DeclaredRowsPayLife off chose %q; the test no longer shows the difference", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want to keep the life", got)
	}
}

func TestDeclaredDrawIsPaidForOnAnEmptyBoard(t *testing.T) {
	in := staffTable(t, 37)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != staffDraw {
		t.Errorf("chose %q, want the card at 37 life with nothing attacking", got)
	}
	on, off := rankValue(t, heuristic.New(), in, staffDraw), rankValue(t, lifeProxyStack(), in, staffDraw)
	if on >= off {
		t.Errorf("priced %.2f with the switch on and %.2f off, want the life to be a cost", on, off)
	}
}

// #7187's Config.RiderRowsPayLife: Staff of Compleation's two rows that
// declare nothing priced kept the LifePayoff proxy once its draw was
// charged its life, and outbid the draw: a proliferate with no counter on
// the table at +1.19, a destroy of its own land at +1.13 (54404 B, turns
// 3 and 4).

const (
	staffProliferate = "Staff of Compleation: {T}, Pay 3 life: Proliferate."
	staffDestroy     = "Staff of Compleation: {T}, Pay 1 life: Destroy target permanent you own."
)

func riderLifeProxy() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.RiderRowsPayLife = false })
}

// staffRowTable is the bot's main phase at 40 life with a Staff carrying
// one row, the given permanents of its own and an opponent's Bear.
func staffRowTable(t *testing.T, row protocol.ActivatedAbilityView, move legal.Move, mine ...protocol.CardView) aiseat.Input {
	t.Helper()
	staff := protocol.CardView{
		InstanceID: cardID(1), Name: "Staff of Compleation", TypeLine: "Artifact", ManaCost: "{3}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{row},
	}
	board := append(mine, staff, creature(cardID(20), 1, "Bear", 2, 2))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(40)), newSeat(1), newSeat(2)},
		withBattlefield(board...), withTurn(3, 0, "precombat_main"))
	return input(0, v, passMove(0), move)
}

func proliferateRow() protocol.ActivatedAbilityView {
	return protocol.ActivatedAbilityView{
		Index: 0, Label: "{T}, Pay 3 life: Proliferate.", LifeCost: 3, TapCost: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"pump"}, Proliferate: 1},
	}
}

func TestProliferateWithNoCounterIsNotPaidFor(t *testing.T) {
	in := staffRowTable(t, proliferateRow(), activateMove(t, 0, cardID(1), staffProliferate, payLife(3)),
		land(cardID(5), 0), land(cardID(6), 0))
	if got := chose(t, in, decide(t, riderLifeProxy(), in)); got != staffProliferate {
		t.Fatalf("with RiderRowsPayLife off chose %q; the test no longer shows the difference", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want to keep 3 life when nothing has a counter", got)
	}
}

func TestProliferateIsPaidForWithCountersToGrow(t *testing.T) {
	var mine []protocol.CardView
	for i := 0; i < 3; i++ {
		c := creature(cardID(5+i), 0, "Servo Host", 3, 3)
		c.Counters = map[string]int{"+1/+1": 2}
		mine = append(mine, c)
	}
	in := staffRowTable(t, proliferateRow(), activateMove(t, 0, cardID(1), staffProliferate, payLife(3)), mine...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != staffProliferate {
		t.Errorf("chose %q, want the proliferate with three creatures to grow at 40 life", got)
	}
}

func TestDestroyingItsOwnLandIsNotPaidFor(t *testing.T) {
	row := protocol.ActivatedAbilityView{
		Index: 0, Label: "{T}, Pay 1 life: Destroy target permanent you own.", LifeCost: 1, TapCost: true,
		LegalTargets: &protocol.LegalTargetsView{Min: 1, Max: 1, Harmful: true},
	}
	mv := activateMove(t, 0, cardID(1), staffDestroy, payLife(1), map[string]string{"kind": "card", "id": cardID(5)})
	in := staffRowTable(t, row, mv, land(cardID(5), 0, tapped()), land(cardID(6), 0, tapped()), land(cardID(7), 0, tapped()))
	// 54404 B, turn 3: +0.18 with the switch off, above passing and only
	// 0.06 under the proliferate that was taken. #7749's OwnLossUntapped
	// also charges the tapped land in full, so it is off here too to show
	// this switch's difference alone.
	offBoth := withConfig(func(c *heuristic.Config) { c.RiderRowsPayLife, c.OwnLossUntapped = false, false })
	if off := rankValue(t, offBoth, in, staffDestroy); off <= 0 {
		t.Fatalf("with RiderRowsPayLife off priced %.2f; the test no longer shows the difference", off)
	}
	if on := rankValue(t, heuristic.New(), in, staffDestroy); on >= 0 {
		t.Errorf("priced %.2f, want destroying its own land below passing", on)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want to keep its land and its life", got)
	}
}
