package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const serumPowderOracle = "4e734493-9cb8-4409-8a30-cc15d519a27e"

func serumPowderCard() game.Card {
	return game.Card{Name: "Serum Powder", TypeLine: "Artifact", ManaCost: "{3}", OracleID: serumPowderOracle}
}

// Serum Powder (#6126): "{T}: Add {C}." and the mulligan clause, both
// declared, and the card shipped Full.
func TestSerumPowderIsRegistered(t *testing.T) {
	s, ok := effects.Lookup(serumPowderOracle)
	if !ok {
		t.Fatal("Serum Powder is not registered")
	}
	if s.Completeness != effects.CompletenessFull || !s.MulliganExileHand {
		t.Fatalf("completeness %v, mulligan clause %v", s.Completeness, s.MulliganExileHand)
	}
	if len(s.ManaAbilities) != 1 || s.ManaAbilities[0].Produced != "{C}" || !s.ManaAbilities[0].Cost.Tap {
		t.Fatalf("mana abilities %+v, want one {T}: Add {C}", s.ManaAbilities)
	}
}

// With the real catalog: the starting seat holding Serum Powder exiles
// its hand, draws that many off the top, and the hand it then keeps is
// the one the CR 103.6 opening-hand actions read — a Leyline it drew
// with the Powder is offered when the window closes.
func TestSerumPowderExilesTheHandAndTheNewHandIsTheOpeningHand(t *testing.T) {
	g := effectstest.OpeningTable(t)
	p := g.Seats[0]
	hand := []game.Card{serumPowderCard()}
	for range 6 {
		hand = append(hand, effectstest.FillerCard("Shock"))
	}
	old := effectstest.HandWith(g, 0, hand...)
	leyline := effectstest.LeylineOfSanctity()
	leyline.InstanceID = uuid.New()
	leyline.Owner, leyline.Controller = p.ID, p.ID
	p.Library.PushTop(leyline)
	libBefore := p.Library.Size()

	if err := g.MulliganExileHand(p.ID, old[0]); err != nil {
		t.Fatalf("MulliganExileHand: %v", err)
	}
	for _, id := range old {
		if p.Hand.Contains(id) || !g.Exile.Contains(id) {
			t.Fatalf("card %v should be in exile, not the hand", id)
		}
	}
	if len(p.Hand.Cards) != 7 || p.Library.Size() != libBefore-7 || p.MulligansTaken != 0 {
		t.Fatalf("hand %d, library %d (want %d), mulligans %d", len(p.Hand.Cards), p.Library.Size(), libBefore-7, p.MulligansTaken)
	}
	if !p.Hand.Contains(leyline.InstanceID) {
		t.Fatal("the top card of the library was not drawn")
	}
	if g.MulliganDecider() != 0 {
		t.Fatalf("decider %d, want seat 0 to decide again", g.MulliganDecider())
	}
	effectstest.KeepAll(t, g)
	offers := effectstest.ChoicesOf(g, game.PendingChoiceConfirm)
	found := false
	for _, c := range offers {
		if c.Chooser == p.ID && c.Source == leyline.InstanceID {
			found = true
		}
	}
	if !found {
		t.Fatalf("the drawn Leyline was not offered when the window closed: %d confirm prompts", len(offers))
	}
}
