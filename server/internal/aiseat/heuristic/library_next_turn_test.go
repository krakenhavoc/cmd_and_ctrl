package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// library_next_turn_test.go covers Config.DrawsKeepNextTurn (#7174): a
// draw that leaves the library fewer cards than the next turn's clock is
// refused.

func drawsPastNextTurn() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.DrawsKeepNextTurn = false
	return c
}

const castDrifter = "Cast Drifter"

// decideDrifter is seat 0's main phase on turn `turn` with a 2/2 flyer
// that draws two as it enters (Mulldrifter's shape) in hand, five lands
// and `library` cards left. Its body keeps the cast worth making when
// the draws are priced at nothing under the clock's floor.
func decideDrifter(t *testing.T, p *heuristic.Policy, turn, library int) string {
	t.Helper()
	d := creature(cardID(1), 0, "Drifter", 2, 2)
	d.ManaCost = "{4}{U}"
	d.Purpose = &protocol.PurposeView{Draws: 2}
	v := newView([]protocol.PlayerView{newSeat(0, withLibraryCount(library), withHand(d)), newSeat(1)},
		withTurn(turn, 0, "precombat_main"), withBattlefield(lands(5)...))
	in := input(0, v, passMove(0), castMove(t, 0, cardID(1), castDrifter))
	return chose(t, in, decide(t, p, in))
}

// Seed 152706 round 16: esper-control on a group-hug table, its library
// losing three or more cards a turn, cast Treasure Cruise at 4 cards for
// the plan behind it and decked at its next draw on 55+ life. At a
// library losing three a turn, a draw of two at 4 cards leaves 2: the
// next turn takes 3. At 5 cards it leaves 3 and is made.
func TestADrawThatLeavesNoNextTurnIsRefused(t *testing.T) {
	for _, tc := range []struct {
		library int
		want    bool
	}{{4, false}, {5, true}, {30, true}} {
		p := heuristic.New()
		decideDrifter(t, p, 2, tc.library+6)
		decideDrifter(t, p, 6, tc.library+3)
		if got := decideDrifter(t, p, 10, tc.library); (got == castDrifter) != tc.want {
			t.Errorf("library %d losing 3 a turn: chose %q, want cast=%v", tc.library, got, tc.want)
		}
	}
	old := heuristic.NewWithConfig(drawsPastNextTurn())
	decideDrifter(t, old, 2, 10)
	decideDrifter(t, old, 6, 7)
	if got := decideDrifter(t, old, 10, 4); got != castDrifter {
		t.Errorf("drawspastnextturn at 4 cards chose %q; the old price cast it", got)
	}
}

// With no history the clock is one card a turn: a draw is made while it
// leaves one card for the next draw step, and refused when it leaves
// none.
func TestADrawKeepsTheNextDrawStep(t *testing.T) {
	if got := decideDrifter(t, heuristic.New(), 9, 3); got != castDrifter {
		t.Errorf("at 3 cards with no history: chose %q, want the cast (1 card left)", got)
	}
	if got := decideDrifter(t, heuristic.New(), 9, 2); got == castDrifter {
		t.Errorf("at 2 cards with no history: chose %q, want it held (0 left)", got)
	}
	if got := decideDrifter(t, heuristic.NewWithConfig(drawsPastNextTurn()), 9, 2); got != castDrifter {
		t.Errorf("drawspastnextturn at 2 cards chose %q; the old price cast it", got)
	}
}

// cruiseValue is the priced value of casting a sorcery that draws three
// (Treasure Cruise's purpose, at {1}{U}) beside a 4/4 for {3}, with six
// lands and `library` cards left, read off the heuristic's trace.
func cruiseValue(t *testing.T, cfg heuristic.Config, library int) float64 {
	t.Helper()
	cruise := sorcery(cardID(1), 0, "Cruise", "{1}{U}", &protocol.PurposeView{Draws: 3})
	beast := handCreature(cardID(2), 0, "{3}")
	v := newView([]protocol.PlayerView{newSeat(0, withLibraryCount(library), withHand(cruise, beast)), newSeat(1)},
		withTurn(9, 0, "precombat_main"), withBattlefield(lands(6)...))
	in := input(0, v, passMove(0), castMove(t, 0, cardID(1), "Cast Cruise"), castMove(t, 0, cardID(2), "Cast Beast"))
	_, tr, err := heuristic.NewWithConfig(cfg).DecideTraced(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range tr.Candidates {
		if c.Index == 1 {
			return c.Value
		}
	}
	t.Fatalf("library %d: the cast was not priced", library)
	return 0
}

// Seed 152706 round 18: a draw of three at a 2-card library was priced as
// the loss it is, then lifted to SpellFloor (+0.10 after the card) as an
// untargeted spell, and the turn plan cast it first beside Feed the
// Swarm. The refused draw now stays refused; with 40 cards nothing
// changes.
func TestARefusedDrawIsNotLiftedToTheSpellFloor(t *testing.T) {
	if got := cruiseValue(t, heuristic.DefaultConfig(), 2); got > -100 {
		t.Errorf("at 2 cards: priced %.2f, want the draw of three refused", got)
	}
	if got := cruiseValue(t, drawsPastNextTurn(), 2); got < 0 {
		t.Errorf("drawspastnextturn at 2 cards priced %.2f; the old price lifted it to the floor", got)
	}
	if got, old := cruiseValue(t, heuristic.DefaultConfig(), 40), cruiseValue(t, drawsPastNextTurn(), 40); got != old || got <= 0 {
		t.Errorf("at 40 cards: priced %.2f, the old price %.2f; a draw the library covers is priced as before", got, old)
	}
}

// folio is a Folio of Fancies controlled by seat `controller`: its
// second activation mills each opponent by the cards in their hand.
func folio(controller int) protocol.CardView {
	return protocol.CardView{
		InstanceID: cardID(70), Name: "Folio", TypeLine: "Artifact — Book",
		Owner: seatID(controller).String(), Controller: seatID(controller).String(), KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{{Kind: "activated", Label: "{2}{U}, {T}: Each opponent mills cards equal to the number of cards in their hand.",
			Purpose: &protocol.PurposeView{EachOpponentMillsCounted: "cards_in_their_hand"}}},
	}
}

// decideDrifterUnderMill is decideDrifter's main phase with `hand` cards
// in hand (the Drifter among them), a maximum hand size of maxHand (-1
// for none) and a Folio on `folioSeat`'s side (-1 for none).
func decideDrifterUnderMill(t *testing.T, library, hand, maxHand, folioSeat int) string {
	t.Helper()
	d := creature(cardID(1), 0, "Drifter", 2, 2)
	d.ManaCost = "{4}{U}"
	d.Purpose = &protocol.PurposeView{Draws: 2}
	me := newSeat(0, withLibraryCount(library))
	me.Hand = protocol.ZoneView{Kind: "hand", Owner: me.ID, Count: hand, Cards: []protocol.CardView{d}}
	me.MaxHandSize = maxHand
	bf := lands(5)
	if folioSeat >= 0 {
		bf = append(bf, folio(folioSeat))
	}
	v := newView([]protocol.PlayerView{me, newSeat(1)}, withTurn(9, 0, "precombat_main"), withBattlefield(bf...))
	in := input(0, v, passMove(0), castMove(t, 0, cardID(1), castDrifter))
	return chose(t, in, decide(t, heuristic.New(), in))
}

// Seed 18210008 turn 41 (#10285): simic-ramp drew 20 at a library of 32
// under an opponent's Folio of Fancies, which also lifts the hand cap,
// and the Folio milled the 12 left. Under an opponent's hand-counted mill
// a draw keeps the hand it leaves in the library as well as the next
// draw: with six cards in hand and no cap, a draw of two at 9 or 10
// cards is refused and one at 20 is made. The bot's own Folio, or none,
// changes nothing, and a hand cap of 7 caps what the mill takes.
func TestADrawKeepsTheHandAnOpponentsHandMillTakes(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		library, maxHand, folio int
		want                    bool
	}{
		{"opponent's folio, library 9", 9, -1, 1, false},
		{"opponent's folio, library 10", 10, -1, 1, false},
		{"opponent's folio, library 20", 20, -1, 1, true},
		{"opponent's folio, hand cap 7, library 10", 10, 7, 1, true},
		{"own folio, library 9", 9, -1, 0, true},
		{"no folio, library 9", 9, -1, -1, true},
	} {
		if got := decideDrifterUnderMill(t, tc.library, 6, tc.maxHand, tc.folio); (got == castDrifter) != tc.want {
			t.Errorf("%s: chose %q, want cast=%v", tc.name, got, tc.want)
		}
	}
}
