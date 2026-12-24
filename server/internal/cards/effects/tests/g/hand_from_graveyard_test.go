package testsg

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	cardsco "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/co"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hand_from_graveyard_test.go is #7242's `hand_from_graveyard` built by the
// engine from the real cards: which of a seat's hand cards would still be
// of use in its graveyard, and that only that seat is told.

const (
	persistOracle   = "367d4cf2-270f-4236-af10-7d5e8ea8c9fe"
	windgraceOracle = "38a55562-1e2d-4240-9454-219a4a25d38d"
	titaniaOracle   = "46c3a69a-4984-40b0-905f-4b0762c7ad72"
	bagOracle       = "63c04040-e109-494e-baa6-c639a6c9a996"
)

func handFromGraveyard(g *game.Game, viewer, seat uuid.UUID) map[string]protocol.HandFromGraveyardView {
	out := map[string]protocol.HandFromGraveyardView{}
	for _, s := range protocol.ViewOfGameFor(g, viewer.String()).Seats {
		if s.ID != seat.String() {
			continue
		}
		for _, r := range s.HandFromGraveyard {
			out[r.Card] = r
		}
	}
	return out
}

// Titania opens a Forest and no other land; without her the list is empty.
func TestHandFromGraveyardSeesTitaniasForests(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.EmptyHandToLibrary(g, me)
	forest := effectstest.PutInHand(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	effectstest.PutInHand(me, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
	if got := handFromGraveyard(g, me.ID, me.ID); len(got) != 0 {
		t.Fatalf("without Titania: %+v, want nothing", got)
	}
	effectstest.SeedPermanentWithOracle(g, me.ID, "Titania, Nature's Force", "Legendary Creature — Elemental", titaniaOracle)
	got := handFromGraveyard(g, me.ID, me.ID)
	if len(got) != 1 || !got[forest.String()].Playable {
		t.Errorf("under Titania: %+v, want the Forest alone, playable", got)
	}
}

// Persist returns a nonlegendary creature card, and Lord Windgrace's −3 a
// land card: each names its source on the card it would take. An
// opponent's Windgrace returns nothing of mine, and no other seat sees the
// rows.
func TestHandFromGraveyardSeesReanimations(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.EmptyHandToLibrary(g, me)
	persist := effectstest.PutInHand(me, game.Card{Name: "Persist", TypeLine: "Sorcery", ManaCost: "{1}{B}", OracleID: persistOracle})
	body := effectstest.PutInHand(me, game.Card{Name: "Big Wurm", TypeLine: "Creature — Wurm", Power: 6, Toughness: 6})
	legend := effectstest.PutInHand(me, game.Card{Name: "Old King", TypeLine: "Legendary Creature — Human", Power: 6, Toughness: 6})
	forest := effectstest.PutInHand(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	effectstest.SeedPermanentWithOracle(g, opp.ID, "Lord Windgrace", "Legendary Planeswalker — Windgrace", windgraceOracle)

	got := handFromGraveyard(g, me.ID, me.ID)
	if len(got) != 1 || !slices.Equal(got[body.String()].ReturnedBy, []string{persist.String()}) {
		t.Fatalf("with Persist: %+v, want the Wurm alone, returned by Persist (not the legend %s)", got, legend)
	}
	walker := effectstest.SeedPermanentWithOracle(g, me.ID, "Lord Windgrace", "Legendary Planeswalker — Windgrace", windgraceOracle)
	got = handFromGraveyard(g, me.ID, me.ID)
	if len(got) != 2 || got[forest.String()].Playable || !slices.Equal(got[forest.String()].ReturnedBy, []string{walker.String()}) {
		t.Errorf("with my Windgrace: %+v, want the Forest returned by him too", got)
	}
	if theirs := handFromGraveyard(g, opp.ID, me.ID); len(theirs) != 0 {
		t.Errorf("another seat is told about my hand: %+v", theirs)
	}
}

// The declarations a discard is priced by: Windgrace's +2 draws one more
// for a land, Currency Converter may exile a discard and Bag of Holding
// does.
func TestDiscardGainDeclarationsReachTheView(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.SeedPermanentWithOracle(g, me.ID, "Lord Windgrace", "Legendary Planeswalker — Windgrace", windgraceOracle)
	effectstest.SeedPermanentWithOracle(g, me.ID, "Currency Converter", "Artifact", cardsco.CurrencyConverterOracle)
	effectstest.SeedPermanentWithOracle(g, me.ID, "Bag of Holding", "Artifact", bagOracle)
	exiles, walkers := map[string]string{}, 0
	for _, c := range protocol.ViewOfGame(g).Battlefield.Cards {
		if c.Name == "Lord Windgrace" {
			walkers++
			ps := c.ActivatedAbilities[0].Purpose
			if ps == nil || ps.DiscardPayoff == nil || ps.DiscardPayoff.Draws != 1 || !slices.Equal(ps.DiscardPayoff.Types, []string{"land"}) {
				t.Errorf("Windgrace's +2 declares %+v, want one more draw for a land", ps)
			}
		}
		for _, r := range c.AbilityRows {
			if r.Purpose != nil && r.Purpose.ExilesDiscard != "" {
				exiles[c.Name] = r.Purpose.ExilesDiscard
			}
		}
	}
	if walkers != 1 {
		t.Fatalf("%d Windgraces in the view, want 1", walkers)
	}
	if len(exiles) != 2 || exiles["Currency Converter"] != "may" || exiles["Bag of Holding"] != "always" {
		t.Errorf("exiles_discard = %v, want the Converter may and the Bag always", exiles)
	}
}

// Currency Converter's question names the card it is about.
func TestCurrencyConverterPromptShowsTheDiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.SeedPermanentWithOracle(g, me.ID, "Currency Converter", "Artifact", cardsco.CurrencyConverterOracle)
	effectstest.EmptyHandToLibrary(g, me)
	pitched := effectstest.HandCardFull(me, "Big Wurm", "Creature — Wurm", "{5}{G}", "", nil)
	g.WithWriteLock(func() { _ = g.DiscardRandomForEffect(me.ID, 1) })
	for i := 0; i < 8 && len(g.PendingChoices) == 0; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	for _, ch := range protocol.ViewOfGameFor(g, me.ID.String()).PendingChoices {
		if ch.Kind == "trigger_prompt" {
			if ch.Subject == nil || ch.Subject.InstanceID != pitched.String() {
				t.Errorf("subject = %+v, want the discarded Wurm", ch.Subject)
			}
			return
		}
	}
	t.Fatal("no trigger prompt from Currency Converter")
}
