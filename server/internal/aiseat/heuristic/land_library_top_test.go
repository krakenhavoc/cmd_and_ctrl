package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// zoneLandMove is a land drop of card id from zone, labelled as the
// server labels one.
func topZoneLandMove(t *testing.T, seat int, id, label, zone string) legal.Move {
	m := landMove(t, seat, id)
	m.Label = label
	m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": zone})
	return m
}

// topOrHand is seat 0's precombat main on turn 7 under Oracle of Mul
// Daya: lands untapped lands, hand land in the hand beside the cards in
// rest, top on top of the library and playable, and drops land drops
// left this turn. The hand land's move comes first.
func topOrHand(t *testing.T, lands, drops int, hand, top protocol.CardView, rest ...protocol.CardView) aiseat.Input {
	t.Helper()
	seat := newSeat(0, withHand(append([]protocol.CardView{hand}, rest...)...))
	seat.Library.Cards = []protocol.CardView{top}
	seat.LandDropsPerTurn = drops
	v := newView(
		[]protocol.PlayerView{seat, newSeat(1)},
		withBattlefield(manaLands(lands, 0, 100)...),
		withTurn(7, 0, "precombat_main"),
	)
	return input(0, v, passMove(0),
		topZoneLandMove(t, 0, hand.InstanceID, "Play "+hand.Name, "hand"),
		topZoneLandMove(t, 0, top.InstanceID, "Play "+top.Name+" from library", "library"))
}

func topTestLand(id, name string, opts ...cardOpt) protocol.CardView {
	c := land(id, 0, opts...)
	c.Name = name
	return c
}

func topEntersTapped() cardOpt {
	return func(c *protocol.CardView) {
		if c.Purpose == nil {
			c.Purpose = &protocol.PurposeView{}
		}
		c.Purpose.LandEntry = "tapped"
	}
}

func topChosenLabel(t *testing.T, cfg heuristic.Config, in aiseat.Input) string {
	t.Helper()
	return in.Moves[decide(t, heuristic.NewWithConfig(cfg), in).Index].Label
}

func withoutLibraryTop() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.LibraryTopLandFirst = false
	return c
}

// Seed 7507401 turn 7 in small: one drop, two untapped lands of the same
// colour, one in hand and one on top. The top one is the free card.
func TestLibraryTopLandGoesBeforeTheHandLand7989(t *testing.T) {
	in := topOrHand(t, 7, 1, topTestLand(cardID(1), "Woodland Mountain"), topTestLand(cardID(2), "Sulfur Mountain"))
	const top = "Play Sulfur Mountain from library"
	if got := topChosenLabel(t, heuristic.DefaultConfig(), in); got != top {
		t.Errorf("chose %q; want %q", got, top)
	}
	if got := topChosenLabel(t, withoutLibraryTop(), in); got == top {
		t.Errorf("switch off chose %q; want the hand land (the move order's tie)", got)
	}
}

// Seed 7507301 turn 4 in small: nothing left to cast, a tapland in hand
// and a basic on top. The idle-tapland tie-break chose the tapland; the
// top land goes first and the tapland waits.
func TestLibraryTopLandGoesBeforeAnIdleTapland7989(t *testing.T) {
	in := topOrHand(t, 4, 1, topTestLand(cardID(1), "Crypt", topEntersTapped()), topTestLand(cardID(2), "Swamp"))
	const top = "Play Swamp from library"
	if got := topChosenLabel(t, heuristic.DefaultConfig(), in); got != top {
		t.Errorf("chose %q; want %q", got, top)
	}
	if got := topChosenLabel(t, withoutLibraryTop(), in); got != "Play Crypt" {
		t.Errorf("switch off chose %q; want Play Crypt (the idle tapland)", got)
	}
}

// One drop left, a four-drop in hand at three lands: the untapped hand
// land casts it this turn and the tapped top land does not, so the hand
// land keeps its place.
func TestHandLandThatCastsTheTurnsSpellStaysFirst7989(t *testing.T) {
	four := creature(cardID(3), 0, "Four Drop", 4, 4)
	four.ManaCost = "{3}{R}"
	in := topOrHand(t, 3, 1, topTestLand(cardID(1), "Mountain"), topTestLand(cardID(2), "Tapped Top", topEntersTapped()), four)
	if got := topChosenLabel(t, heuristic.DefaultConfig(), in); got != "Play Mountain" {
		t.Errorf("chose %q; want Play Mountain, which casts Four Drop", got)
	}
}

// Two drops left (Oracle's extra drop): both lands are played this turn,
// so the top one goes first even when the hand land would cast a spell.
func TestTopLandGoesFirstWithTwoDropsLeft7989(t *testing.T) {
	four := creature(cardID(3), 0, "Four Drop", 4, 4)
	four.ManaCost = "{3}{R}"
	in := topOrHand(t, 3, 2, topTestLand(cardID(1), "Mountain"), topTestLand(cardID(2), "Tapped Top", topEntersTapped()), four)
	if got := topChosenLabel(t, heuristic.DefaultConfig(), in); got != "Play Tapped Top from library" {
		t.Errorf("chose %q; want the top land first with two drops left", got)
	}
}

// A land offered from exile (Valakut Exploration's, which lapses at the
// end of the turn) keeps its place: the rule adds nothing to the top land.
func TestExiledLandOnOfferLeavesTheTopLandAlone7989(t *testing.T) {
	in := topOrHand(t, 7, 1, topTestLand(cardID(1), "Mountain"), topTestLand(cardID(2), "Top Mountain"))
	ex := topTestLand(cardID(4), "Exiled Mountain")
	in.View.Exile = protocol.ZoneView{Kind: "exile", Count: 1, Cards: []protocol.CardView{ex}}
	in.Moves = append(in.Moves, topZoneLandMove(t, 0, ex.InstanceID, "Play Exiled Mountain from exile", "exile"))
	on := rankValue(t, heuristic.NewWithConfig(heuristic.DefaultConfig()), in, "Play Top Mountain from library")
	off := rankValue(t, heuristic.NewWithConfig(withoutLibraryTop()), in, "Play Top Mountain from library")
	if on != off {
		t.Errorf("top land priced %.3f with the switch, %.3f without; want no change beside an exiled land", on, off)
	}
}
