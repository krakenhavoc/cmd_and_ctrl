package mcpseat

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7600: a companion waits outside the game's zones, in its player's
// view. Its move is headed like any other card's, and `card` reads it.
func TestTheCompanionMoveIsHeadedByTheCard(t *testing.T) {
	f := newFakeServer(t)
	s := newTestSeat(t, nil)
	joinFake(t, f, s)
	v := activeView(f)
	jegantha := protocol.CardView{InstanceID: uuid.NewString(), Name: "Jegantha, the Wellspring", ManaCost: "{4}{R/G}",
		TypeLine: "Legendary Creature — Elemental Elk", Power: 5, Toughness: 5, Owner: f.playerID.String()}
	take := func(c protocol.CardView) legal.Move {
		return legal.Move{Type: "special_action", Player: f.playerID, Kind: legal.KindSpecialAction, Label: "Pay {3}: put " + c.Name + " into your hand (companion)",
			Source: uuid.MustParse(c.InstanceID), Params: mustJSON(map[string]string{"kind": "companion", "card_id": c.InstanceID})}
	}
	v.Seats[0].Companion = &jegantha
	f.setState(v, []legal.Move{f.pass(), take(jegantha)}, false)
	_, text := decisionWindow(t, s)
	want := "Jegantha, the Wellspring {4}{R/G} (companion, outside the game) [" + jegantha.InstanceID + "]:\n" +
		"  1: Pay {3}: put Jegantha, the Wellspring into your hand (companion)\n"
	if !strings.Contains(text, want) {
		t.Errorf("want:\n%s\nin:\n%s", want, text)
	}
	if r, _ := s.Card(context.Background(), CardInput{Ref: jegantha.InstanceID}); r.IsError || !strings.Contains(r.Text, "power/toughness now: 5/5") {
		t.Errorf("card by id: %s", r.Text)
	}

	if r, _ := s.Card(context.Background(), CardInput{Ref: "jegantha, the wellspring"}); r.IsError || !strings.Contains(r.Text, "(companion, outside the game)") {
		t.Errorf("card by name: %s", r.Text)
	}
	// legal_moves takes the companion's id as it takes any card's.
	if r, _ := s.LegalMoves(context.Background(), LegalMovesInput{Card: jegantha.InstanceID}); strings.Contains(r.Text, "is visible to you") {
		t.Errorf("legal_moves by card: %s", r.Text)
	}
	// An opponent's revealed companion is public too.
	v.Seats[1].Companion = &protocol.CardView{InstanceID: uuid.NewString(), Name: "Obosh, the Preypiercer", ManaCost: "{3}{B/R}{B/R}"}
	f.setState(v, []legal.Move{f.pass(), take(jegantha)}, false)
	decisionWindow(t, s)
	waitFor(t, "the opponent's companion", func() bool {
		r, _ := s.Card(context.Background(), CardInput{Ref: "Obosh, the Preypiercer"})
		return !r.IsError && strings.Contains(r.Text, "cost: {3}{B/R}{B/R}")
	})

	// Several (The Keeper of Kaldra): each is found, once.
	lurrus := jegantha
	lurrus.InstanceID, lurrus.Name, lurrus.ManaCost = uuid.NewString(), "Lurrus of the Dream-Den", "{1}{W/B}{W/B}"
	v.Seats[0].Companions = []protocol.CardView{jegantha, lurrus}
	if got := cardRef(&v, lurrus.InstanceID); got != "Lurrus of the Dream-Den {1}{W/B}{W/B} (companion, outside the game) ["+lurrus.InstanceID+"]" {
		t.Errorf("the second companion: %s", got)
	}
	n := 0
	eachCard(&v, func(c *protocol.CardView, _ string) bool {
		if c.InstanceID == jegantha.InstanceID {
			n++
		}
		return true
	})
	if n != 1 {
		t.Errorf("the first companion was visited %d times", n)
	}
	// Nothing is guessed about a card the view does not hold.
	if got := cardRef(&v, "x"); got != "card x" {
		t.Errorf("an unknown card: %s", got)
	}
}
