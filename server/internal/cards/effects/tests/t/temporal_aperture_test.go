package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const temporalApertureOracle = "549fe3ff-70aa-4543-b427-40b814b29894"

func TestTemporalApertureIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(temporalApertureOracle)
	if !ok || spec.Name != "Temporal Aperture" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// apertureTable puts Temporal Aperture under the active player in a main
// phase with a one-card library (so the shuffle leaves it on top) and
// activates it. It returns the game, the player and the library card.
func apertureTable(t *testing.T, top game.Card) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	aperture := effectstest.PushCatalogPermanent(g, me.ID, "Temporal Aperture", "Artifact", temporalApertureOracle, false)
	top.InstanceID = uuid.New()
	top.Owner, top.Controller = me.ID, me.ID
	g.WithWriteLock(func() {
		me.Library.Cards = nil
		me.Library.PushTop(top)
	})
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{C}")
	effectstest.P7Activate(t, g, me, aperture, 0, game.ActivateAbilityParams{})
	return g, me, top.InstanceID
}

// apertureViewCastable reads castable_here off the viewer's own library
// view: the client's half of the permission.
func apertureViewCastable(t *testing.T, g *game.Game, viewer, card uuid.UUID) bool {
	t.Helper()
	v := protocol.ViewOfGameFor(g, viewer.String())
	for _, seat := range v.Seats {
		for _, c := range seat.Library.Cards {
			if c.InstanceID == card.String() {
				return c.CastableHere
			}
		}
	}
	t.Fatalf("card %s is not in any library view", card)
	return false
}

func apertureKnowers(g *game.Game, owner uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	g.WithWriteLock(func() { out, _ = g.LibraryTopKnowersLocked(owner) })
	return out
}

// The revealed card may be cast without paying its mana cost, X = 0
// (CR 107.3b), and the top card is revealed to every player while the
// permission lasts (CR 401.5).
func TestTemporalApertureCastsTheTopCardFreeAndRevealsIt(t *testing.T) {
	g, me, top := apertureTable(t, game.Card{Name: "Big X Spell", TypeLine: "Sorcery", ManaCost: "{X}{R}{R}"})
	if n := len(apertureKnowers(g, me.ID)); n != len(g.Seats) {
		t.Fatalf("the top card is known to %d seats, want every seat (revealed)", n)
	}
	if !apertureViewCastable(t, g, me.ID, top) {
		t.Error("the client is not offered the top card")
	}
	if err := g.CastSpell(me.ID, top, game.CastSpellParams{FromZone: "library", Strict: true}); err != nil {
		t.Fatalf("cast the top card without paying its mana cost: %v", err)
	}
	item := g.StackMeta[top]
	if item == nil || item.XValue != 0 {
		t.Fatalf("the spell's X = %+v, want 0", item)
	}
	if len(apertureKnowers(g, me.ID)) != 0 {
		t.Error("the library stays revealed after the card left the top")
	}
}

// A land on top is played, not cast, and uses the turn's land play.
func TestTemporalAperturePlaysALandOnTop(t *testing.T) {
	g, me, top := apertureTable(t, game.Card{Name: "Top Forest", TypeLine: "Basic Land — Forest"})
	if err := g.CastSpell(me.ID, top, game.CastSpellParams{FromZone: "library", Strict: true}); err != nil {
		t.Fatalf("play the land on top: %v", err)
	}
	if !g.Battlefield.Contains(top) {
		t.Fatal("the land did not enter the battlefield")
	}
}

// "For as long as that card remains on top": a card put on top of it
// ends the permission and the reveal, and drawing that card off again
// does not bring them back (CR 611.2b).
func TestTemporalApertureEndsWhenTheCardIsCoveredAndDoesNotRestart(t *testing.T) {
	g, me, top := apertureTable(t, game.Card{Name: "Covered Spell", TypeLine: "Sorcery", ManaCost: "{3}"})
	cover := effectstest.RfdHandCard(me, "Cover", "Instant", "{U}", "", 0, 0)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneLibrary, Owner: me.ID}, cover); err != nil {
		t.Fatalf("put a card on top: %v", err)
	}
	if err := g.CastSpell(me.ID, top, game.CastSpellParams{FromZone: "library", Strict: true}); err == nil {
		t.Fatal("a covered card was cast from the library")
	}
	if len(apertureKnowers(g, me.ID)) != 0 {
		t.Error("the new top card is revealed")
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneLibrary, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, cover); err != nil {
		t.Fatalf("take the cover back: %v", err)
	}
	if err := g.CastSpell(me.ID, top, game.CastSpellParams{FromZone: "library", Strict: true}); err == nil {
		t.Fatal("the permission began again once the card was back on top")
	}
	if len(apertureKnowers(g, me.ID)) != 0 {
		t.Error("the reveal began again")
	}
}

// Until end of turn: the next turn the card on top is not opened.
func TestTemporalApertureEndsAtEndOfTurn(t *testing.T) {
	g, me, top := apertureTable(t, game.Card{Name: "Instant On Top", TypeLine: "Instant", ManaCost: "{2}"})
	effectstest.AdvanceTo(t, g, game.StepCleanup)
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatalf("advance into the next turn: %v", err)
	}
	g.WithWriteLock(func() {
		if me.Library.Size() == 0 {
			t.Fatal("the library is empty")
		}
	})
	if err := g.CastSpell(me.ID, top, game.CastSpellParams{FromZone: "library", Strict: true}); err == nil {
		t.Fatal("the permission outlived the turn")
	}
}
