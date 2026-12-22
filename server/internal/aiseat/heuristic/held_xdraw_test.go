package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// held_xdraw_test.go is #6770's Config.InstantKeepsHeldX (held_xdraw.go).

func instantShrinksX() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.InstantKeepsHeldX = false })
}

// heldXTable is curated 150000 game 2375e93c, seat 0, round 9 cut down:
// seat 3's main phase (seat 0 is next), eleven untapped Mountains, Pull
// from Tomorrow ({X}{R}{R}) offered at X=9, and `other`, an instant
// with no declared purpose, offered beside it.
func heldXTable(t *testing.T, step string, other protocol.CardView) aiseat.Input {
	t.Helper()
	pull := pullFromTomorrow(cardID(20))
	pull.ManaCost = "{X}{R}{R}"
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(pull, other)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(manaLands(11, 0, 100)...),
		withTurn(9, 3, step),
	)
	v.Turn.PriorityHolder = 0
	m := pullX(t, pull.InstanceID, 9)
	m.Label = "Cast Pull from Tomorrow for X=9"
	return input(0, v, passMove(0), m, castMove(t, 0, other.InstanceID, "Cast "+other.Name))
}

// 2375e93c round 9: Return of the Wildspeaker's pump mode, cast in an
// opponent's main phase for its mana-value price, took Pull from
// Tomorrow from X=9 to X=3. Five mana of an undeclared instant is worth
// less than the cards it costs the draw, so the bot passes and keeps X.
func TestInstantWaitsForAHeldXDraw(t *testing.T) {
	pump := spell(cardID(21), 0, "Wild Pump", "{4}{R}")
	in := heldXTable(t, "precombat_main", pump)
	if got := chose(t, in, decide(t, instantShrinksX(), in)); got != "Cast Wild Pump" {
		t.Fatalf("with InstantKeepsHeldX off chose %q; the test no longer shows the difference", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for the end step before my turn") || !strings.Contains(d.Reason, "X=4") {
		t.Errorf("chose %q (%q), want a pass that keeps Pull from Tomorrow at X=9", got, d.Reason)
	}
}

// A cast worth more than the cards it costs is still made: Counterspell
// at an opponent's Wrath of God that would take the bot's three 4/4s
// costs Pull from Tomorrow two cards and is cast. In the end step before
// the bot's turn the guard is off.
func TestCounterStillSpendsAHeldXDraw(t *testing.T) {
	in := heldXTable(t, "precombat_main", spell(cardID(21), 0, "Wild Pump", "{4}{R}"))
	w, item := wrath(3, cardID(30))
	in.View.Stack = protocol.ZoneView{Kind: "stack", Count: 1, Cards: []protocol.CardView{w}}
	in.View.StackItems = []protocol.StackItemView{item}
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, bigArmy(0, 3, 60)...)
	in.View.Battlefield.Count = len(in.View.Battlefield.Cards)
	cs := counterspell(cardID(22))
	in.View.Seats[0].Hand.Cards = append(in.View.Seats[0].Hand.Cards, cs)
	in.View.Seats[0].Hand.Count++
	label := "Cast Counterspell targeting Wrath of God"
	in.Moves = append(in.Moves, castMove(t, 0, cs.InstanceID, label, cardTarget(w.InstanceID)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != label {
		t.Errorf("chose %q, want the counter at the wrath", got)
	}
	// The end step before the bot's turn is the draw's own window: no
	// guard there.
	in = heldXTable(t, "end", spell(cardID(21), 0, "Wild Pump", "{4}{R}"))
	if d := decide(t, heuristic.New(), in); strings.Contains(d.Reason, "which leaves it X=") {
		t.Errorf("end step before my turn: %q, want no X guard there", d.Reason)
	}
}

func TestBaselineConfigLetsAnInstantShrinkAHeldXDraw(t *testing.T) {
	if heuristic.BaselineConfig().InstantKeepsHeldX {
		t.Error("BaselineConfig keeps a held X draw's X; want it off")
	}
	if !heuristic.DefaultConfig().InstantKeepsHeldX {
		t.Error("DefaultConfig lets an instant shrink a held X draw; want it on")
	}
}
