package testsm

import (
	"testing"

	"github.com/google/uuid"

	cardslu "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/lu"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func TestMalcolmHasFlashAndFlying(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.PushMalcolm(t, g, me.ID, 0)
	got := effectstest.EffectiveAbilities(t, g, id)
	for _, want := range []string{"flash", "flying"} {
		found := false
		for _, a := range got {
			if a == want {
				found = true
			}
		}
		if !found {
			t.Errorf("abilities %v missing %q", got, want)
		}
	}
}

// TestMalcolmCountsThenLootsAndOffersNothingBelowFour is the ordinary
// hit: one counter, draw one, discard one, and no free cast.
func TestMalcolmCountsThenLootsAndOffersNothingBelowFour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	id := effectstest.PushMalcolm(t, g, me.ID, 0)
	effectstest.AdvanceToMain(t, g)

	hand, graves := me.Hand.Size(), me.Graveyard.Size()
	effectstest.DealCombatDamageToPlayer(g, id, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)

	if c := effectstest.FindTestCard(g, id); c == nil || c.Counters[cardslu.MalcolmChorusCounter] != 1 {
		t.Fatalf("chorus counters after one hit = %v, want 1", c)
	}
	// The draw is above the discard, so the prompt is over a hand that
	// already holds the new card.
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand while the discard prompt is open = %d, want %d — draw, THEN discard", got, hand+1)
	}
	effectstest.DiscardFromHand(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)

	if got := me.Graveyard.Size(); got != graves+1 {
		t.Errorf("graveyard %d → %d, want one card discarded", graves, got)
	}
	if effectstest.ResolutionCastOfferFor(g, me.ID) != nil {
		t.Error("a free cast was offered at one chorus counter; the card prints four or more")
	}
}

// malcolmDiscards connects with three chorus counters already there, discards
// `card`, and stops at whatever is asked next.
func malcolmDiscards(t *testing.T, card game.Card) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	id := effectstest.PushMalcolm(t, g, me.ID, 3)
	effectstest.AdvanceToMain(t, g)
	card.InstanceID, card.Owner, card.Controller = uuid.New(), me.ID, me.ID
	me.Hand.PushTop(card)
	effectstest.DealCombatDamageToPlayer(g, id, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindTestCard(g, id); c == nil || c.Counters[cardslu.MalcolmChorusCounter] != 4 {
		t.Fatalf("chorus counters = %v, want 4", c)
	}
	effectstest.AnswerDiscard(t, g, me.ID, card.InstanceID)
	if !me.Graveyard.Contains(card.InstanceID) {
		t.Fatal("the pitched card is not in the graveyard")
	}
	return g, me, card.InstanceID
}

// The fourth counter arrives, and the discarded card is offered once, during
// the resolution: an instant, a sorcery or a creature card (#9256).
func TestMalcolmAtFourChorusCountersCastsTheDiscardedCardForFree(t *testing.T) {
	for _, typeLine := range []string{"Instant", "Sorcery", "Creature — Bear"} {
		g, me, pitch := malcolmDiscards(t, game.Card{Name: "Pitched Spell", TypeLine: typeLine, ManaCost: "{4}{U}{U}", Toughness: 2})
		c := effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, pitch)
		if len(g.PendingChoices) != 1 || c.DeclineLabel != "Leave it in the graveyard" {
			t.Errorf("%s: %d questions, %+v", typeLine, len(g.PendingChoices), c)
		}
		g = effectstest.RestoreRoundTrip(t, g, true)
		me = g.PlayerByIDForEffect(me.ID)
		if err := effectstest.CastThroughResolutionCast(t, g, me.ID, pitch, game.CastSpellParams{Strict: true}); err != nil {
			t.Fatalf("%s: the free cast: %v", typeLine, err)
		}
		effectstest.CastInsideTheResolution(t, g, pitch)
		if !g.Stack.Contains(pitch) || len(me.ManaPool) != 0 || len(me.CastPermissions) != 0 {
			t.Errorf("%s: on the stack %v, pool %v, permissions %+v", typeLine, g.Stack.Contains(pitch), me.ManaPool, me.CastPermissions)
		}
	}
}

func TestMalcolmDeclinedCardCannotBeCastLater(t *testing.T) {
	g, me, pitch := malcolmDiscards(t, game.Card{Name: "Pitched Spell", TypeLine: "Instant", ManaCost: "{4}{U}{U}"})
	effectstest.DeclineResolutionCast(t, g, me.ID)
	if g.ResolutionPaused() || len(g.PendingChoices) != 0 || len(me.CastPermissions) != 0 {
		t.Fatalf("still open: %+v, permissions %+v", g.PendingChoices, me.CastPermissions)
	}
	if err := g.CastSpell(me.ID, pitch, game.CastSpellParams{Strict: true, FromZone: "graveyard"}); err == nil {
		t.Error("the declined card was cast later")
	}
}

// Malcolm leaves while his trigger is on the stack: the count he left with is
// the one read (CR 608.2h).
func TestMalcolmLeftWithFourCountersStillOffersTheCard(t *testing.T) {
	for counters, want := range map[int]bool{4: true, 3: false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		id := effectstest.PushMalcolm(t, g, me.ID, counters)
		effectstest.AdvanceToMain(t, g)
		pitch := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: pitch, Name: "Pitched Spell", TypeLine: "Instant", ManaCost: "{4}{U}{U}", Owner: me.ID, Controller: me.ID})
		effectstest.DealCombatDamageToPlayer(g, id, opp.ID, 2)
		g.RunStateChecksForTest()
		effectstest.B27Kill(g, id)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerDiscard(t, g, me.ID, pitch)
		if got := effectstest.ResolutionCastOfferFor(g, me.ID) != nil; got != want {
			t.Errorf("left with %d counters: offered %v, want %v", counters, got, want)
		}
	}
}

func TestMalcolmADiscardedLandAsksNothing(t *testing.T) {
	g, me, land := malcolmDiscards(t, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	if g.ResolutionPaused() || len(g.PendingChoices) != 0 || len(me.CastPermissions) != 0 {
		t.Errorf("a discarded land asked %+v, permissions %+v", g.PendingChoices, me.CastPermissions)
	}
	if !me.Graveyard.Contains(land) {
		t.Error("the land left the graveyard")
	}
}

// A game saved by the old code: its rest-of-turn permission still casts.
func TestMalcolmOldPermissionStillCasts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	pitch := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: pitch, Name: "Pitched Spell", TypeLine: "Instant", ManaCost: "{4}{U}{U}", Owner: me.ID, Controller: me.ID})
		g.GrantCastPermissionOverCardForEffect(pitch, game.CastPermission{Player: me.ID, Zone: game.ZoneGraveyard, Cost: "{0}", CastOnly: true,
			Timing: game.TimingFlash, Label: "Malcolm, Alluring Scoundrel — cast it without paying its mana cost"})
	})
	g = effectstest.RestoreRoundTrip(t, g, true)
	if err := g.CastSpell(me.ID, pitch, game.CastSpellParams{FromZone: "graveyard", Strict: true}); err != nil {
		t.Errorf("the saved permission no longer casts: %v", err)
	}
}
