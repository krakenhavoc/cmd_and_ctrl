package testsr

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// remnants_of_beleren_test.go — S82 GAP10 batch j001 (#6479): Remnants of
// Beleren's empower replacement, its Empower Jace 1 and its spellbook draft.

const remnantsOracle = "39979a38-49c2-4cb7-bb31-9c31a8ca1ed1"

func remnantsSetup(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	r := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Remnants of Beleren", "Artifact", remnantsOracle, false)
	return g, me, r
}

func remnantsPushJaceCard(g *game.Game, owner uuid.UUID, loyalty int) uuid.UUID {
	id := uuid.New()
	g.Battlefield.PushTop(game.Card{
		InstanceID: id, Name: "Jace, Reality Sculptor", TypeLine: effectstest.JaceRealitySculptorTypeLine,
		OracleID: effectstest.OracleJaceRealitySculptor, Owner: owner, Controller: owner,
		Counters: map[string]int{game.CounterLoyalty: loyalty},
	})
	return id
}

// With no Jace to put counters on, the replacement asks nothing and
// "{T}: Empower Jace 1." makes a Jace token with one loyalty.
func TestRemnantsOfBelerenEmpowersJaceOneWithNoJace(t *testing.T) {
	g, me, r := remnantsSetup(t)
	effectstest.B16Activate(t, g, me.ID, r, 0, game.ActivateAbilityParams{})
	if c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID); c != nil {
		t.Fatalf("asked %q with no Jace to put counters on", c.Reason)
	}
	if got := effectstest.LoyaltyCount(g, effectstest.OnlyJaceToken(t, g, me.ID)); got != 1 {
		t.Fatalf("Jace token loyalty %d, want 1", got)
	}
	if !effectstest.B16Tapped(t, g, r) {
		t.Fatal("Remnants of Beleren did not tap")
	}
}

// With a Jace planeswalker card, the controller may instead put the
// counters on it: no token is made.
func TestRemnantsOfBelerenPutsTheCountersOnAJaceCardInstead(t *testing.T) {
	g, me, r := remnantsSetup(t)
	jace := remnantsPushJaceCard(g, me.ID, 4)
	effectstest.B16Activate(t, g, me.ID, r, 0, game.ActivateAbilityParams{})
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID)
	if c == nil {
		t.Fatal("the replacement asked nothing")
	}
	if c.ChooseMin != 0 || c.ChooseMax != 1 || !slices.Equal(c.ChooseCards, []uuid.UUID{jace}) {
		t.Fatalf("offers %v (%d..%d), want just the Jace, up to one", c.ChooseCards, c.ChooseMin, c.ChooseMax)
	}
	effectstest.AnswerOwnPermanents(t, g, me.ID, jace)
	effectstest.SettleAnsweringProliferate(t, g)
	if got := effectstest.LoyaltyCount(g, jace); got != 5 {
		t.Fatalf("Jace loyalty %d, want 4+1", got)
	}
	if got := len(effectstest.JaceTokensOf(g, me.ID)); got != 0 {
		t.Fatalf("%d Jace tokens made, want none (the action was replaced)", got)
	}
}

// Declining (no Jace chosen) empowers Jace as printed: a token with the
// counters, the Jace card untouched.
func TestRemnantsOfBelerenDeclinedEmpowersAsPrinted(t *testing.T) {
	g, me, r := remnantsSetup(t)
	jace := remnantsPushJaceCard(g, me.ID, 4)
	effectstest.B16Activate(t, g, me.ID, r, 0, game.ActivateAbilityParams{})
	effectstest.AnswerOwnPermanents(t, g, me.ID)
	effectstest.SettleAnsweringProliferate(t, g)
	if got := effectstest.LoyaltyCount(g, effectstest.OnlyJaceToken(t, g, me.ID)); got != 1 {
		t.Fatalf("Jace token loyalty %d, want 1", got)
	}
	if got := effectstest.LoyaltyCount(g, jace); got != 4 {
		t.Fatalf("the Jace card went to %d loyalty", got)
	}
}

// The replacement is its controller's: another card's Empower Jace is
// replaced too, and an opponent's Remnants does nothing for me.
func TestRemnantsOfBelerenReplacesAnotherCardsEmpowerAndOnlyItsController(t *testing.T) {
	g, me, _ := remnantsSetup(t)
	tok := effectstest.SeedJaceToken(t, g, me.ID, 2)
	effectstest.CastProtegesAwakening(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID) == nil {
		t.Fatal("Protege's Awakening's Empower Jace 6 was not offered the replacement")
	}
	effectstest.AnswerOwnPermanents(t, g, me.ID, tok)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LoyaltyCount(g, tok); got != 8 {
		t.Fatalf("Jace token loyalty %d, want 2+6", got)
	}

	g2 := effectstest.NewCatalogGame(t)
	effectstest.ToMain(t, g2)
	active := g2.Seats[g2.Turn.ActiveSeat]
	var opp *game.Player
	for _, s := range g2.Seats {
		if s.ID != active.ID {
			opp = s
			break
		}
	}
	effectstest.PushCatalogPermanentWithID(g2, uuid.New(), opp.ID, "Remnants of Beleren", "Artifact", remnantsOracle, false)
	effectstest.SeedJaceToken(t, g2, active.ID, 2)
	effectstest.CastProtegesAwakening(t, g2)
	effectstest.PassPriorityAroundTable(t, g2)
	if c := effectstest.LatestChoiceOfKindFor(g2, game.PendingChoiceOwnPermanents, active.ID); c != nil {
		t.Fatalf("an opponent's Remnants asked %q", c.Reason)
	}
}

// "{1}{U}, {T}: Draft a card from the Beleren Spellbook.": three of the
// fifteen Jaces are offered and the one taken is conjured into the hand,
// a catalog card.
func TestRemnantsOfBelerenDraftsFromTheBelerenSpellbook(t *testing.T) {
	g, me, r := remnantsSetup(t)
	effectstest.FillPoolColored(me, "U", 2)
	if err := g.ActivateCatalogAbility(me.ID, r, 1, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate the draft: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil {
		t.Fatal("no draft pick is open")
	}
	book := effects.Spellbook("Remnants of Beleren")
	if len(book) != 15 || len(pick.PickOptions) != effects.SpellbookDraftSize {
		t.Fatalf("book %d names, %d offered", len(book), len(pick.PickOptions))
	}
	for _, o := range pick.PickOptions {
		if !slices.Contains(book, o.Label) {
			t.Fatalf("offered %q, not in the Beleren Spellbook", o.Label)
		}
	}
	took := pick.PickOptions[0].Label
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	c, ok := effectstest.HandCardNamed(me, took)
	if !ok || !c.Conjured {
		t.Fatalf("%q is not a conjured card in hand", took)
	}
	if _, ok := effects.Lookup(c.OracleID); !ok {
		t.Fatalf("the drafted %q is not a catalog card", took)
	}
}

// The draft costs {1}{U}: a pool with only colourless mana is refused.
func TestRemnantsOfBelerenDraftNeedsBlue(t *testing.T) {
	g, me, r := remnantsSetup(t)
	effectstest.FillPool(me, 2)
	if err := g.ActivateCatalogAbility(me.ID, r, 1, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("drafted without {U}")
	}
}
