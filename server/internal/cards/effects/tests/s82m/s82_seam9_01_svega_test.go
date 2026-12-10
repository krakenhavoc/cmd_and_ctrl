package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam9_01_svega_test.go — S82 seam S9-01 (#6479): Svega's
// landfall loyalty counter, its −2 Attendees (self-defined, all colours)
// counted by distinct planeswalker types, and its −X copy of a named
// Elspeth, Teferi, Liliana, Chandra or Garruk card with mana value X, cast
// for free.

const svegaOracle = "fe68fca9-7975-4ad6-a49e-1ed78b815511"

func svegaOnBattlefield(t *testing.T, g *game.Game, owner uuid.UUID, loyalty int) uuid.UUID {
	t.Helper()
	id := effectstest.PushCatalogPermanent(g, owner, "Svega, the Unconventional", "Legendary Planeswalker — Svega", svegaOracle, false)
	effectstest.PutCounters(t, g, id, game.CounterLoyalty, loyalty)
	return id
}

func TestSvegaIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, svegaOracle, "Svega, the Unconventional")
	if effects.SelfDefinedTokens["1/1 white and blue and black and red and green Attendee"] != svegaOracle {
		t.Error("the Attendee is not recorded as defined by Svega")
	}
}

func TestSvegaLandfallPutsALoyaltyCounterOnTargetPlaneswalker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	svega := svegaOnBattlefield(t, g, me.ID, 3)
	other := effectstest.PushCatalogPermanent(g, me.ID, "Other Walker", "Legendary Planeswalker — Jace", "", false)
	effectstest.PutCounters(t, g, other, game.CounterLoyalty, 2)
	effectstest.EnterFromHand(t, g, me.ID, "Forest", "Basic Land — Forest", "")
	effectstest.AnswerPickTargetIfOpen(t, g, other)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LoyaltyOf(g, other); got != 3 {
		t.Errorf("the target has %d loyalty, want 3", got)
	}
	if got := effectstest.LoyaltyOf(g, svega); got != 3 {
		t.Errorf("Svega has %d loyalty, want 3", got)
	}
}

func TestSvegaMinusTwoMakesAnAttendeePerPlaneswalkerType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	svega := svegaOnBattlefield(t, g, me.ID, 3)
	// Svega, Jace and Chandra; a second Jace adds nothing, an opponent's
	// Garruk is not yours.
	for name, tl := range map[string]string{"Jace One": "Planeswalker — Jace", "Jace Two": "Planeswalker — Jace", "Chandra One": "Planeswalker — Chandra"} {
		effectstest.PutCounters(t, g, effectstest.PushCatalogPermanent(g, me.ID, name, tl, "", false), game.CounterLoyalty, 2)
	}
	effectstest.PutCounters(t, g, effectstest.PushCatalogPermanent(g, opp.ID, "Their Walker", "Legendary Planeswalker — Garruk", "", false), game.CounterLoyalty, 2)
	if err := g.ActivateCatalogAbility(me.ID, svega, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("−2: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var attendees []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Attendee" && c.IsToken() && c.Controller == me.ID {
			attendees = append(attendees, c)
		}
	}
	if len(attendees) != 3 {
		t.Fatalf("%d Attendees, want 3 (Svega, Jace, Chandra)", len(attendees))
	}
	a := attendees[0]
	if a.Power != 1 || a.Toughness != 1 || !a.IsCreature() || !a.HasSubtype("Attendee") {
		t.Errorf("the Attendee is %+v", a)
	}
	for _, col := range []string{"W", "U", "B", "R", "G"} {
		if !a.HasColor(col) {
			t.Errorf("the Attendee is not %s", col)
		}
	}
}

func TestSvegaMinusXCopiesANamedPlaneswalkerOfManaValueXAndCastsItFree(t *testing.T) {
	s803Install(t,
		s803Card("pool-chandra-3", "Pool Chandra", "Legendary Planeswalker — Chandra", "{1}{R}{R}", 0, 0),
		s803Card("pool-teferi-3", "Pool Teferi", "Legendary Planeswalker — Teferi", "{1}{W}{U}", 0, 0),
		s803Card("pool-teferi-4", "Big Teferi", "Legendary Planeswalker — Teferi", "{2}{W}{U}", 0, 0),
		s803Card("pool-jace-3", "Pool Jace", "Legendary Planeswalker — Jace", "{1}{U}{U}", 0, 0),
		s803Card("pool-garruk-creature", "Garruk Fan", "Creature — Human", "{1}{G}{G}", 2, 2))
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	svega := svegaOnBattlefield(t, g, me.ID, 4)
	if err := g.ActivateCatalogAbility(me.ID, svega, 1, game.ActivateAbilityParams{Strict: true, XValue: 3}); err != nil {
		t.Fatalf("−X: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LoyaltyOf(g, svega); got != 1 {
		t.Errorf("Svega has %d loyalty after −3, want 1", got)
	}
	prompt := s803NamePrompt(g, me.ID)
	if prompt == nil {
		t.Fatal("no card-name prompt")
	}
	if !slices.Equal(prompt.NameVocabulary, []string{"Pool Chandra", "Pool Teferi"}) {
		t.Errorf("offered %v, want [Pool Chandra Pool Teferi]", prompt.NameVocabulary)
	}
	for _, bad := range []string{"Big Teferi", "Pool Jace", "Garruk Fan"} {
		if err := g.ResolveCardNameChoice(prompt.ID, me.ID, bad); err == nil {
			t.Errorf("the prompt took %q", bad)
		}
	}
	if err := g.ResolveCardNameChoice(prompt.ID, me.ID, "Pool Teferi"); err != nil {
		t.Fatalf("name Pool Teferi: %v", err)
	}
	copies := s803OutsideCopies(me)
	if len(copies) != 1 || copies[0].Name != "Pool Teferi" {
		t.Fatalf("copies outside the game: %+v, want one Pool Teferi", copies)
	}
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, copies[0].InstanceID, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("casting the copy for free: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if !slices.ContainsFunc(g.Events, func(ev game.Event) bool { return ev.Kind == game.EventCast && ev.CardID == copies[0].InstanceID }) {
		t.Error("the copy was never cast")
	}
}
