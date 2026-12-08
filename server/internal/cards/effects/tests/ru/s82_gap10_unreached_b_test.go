package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap10_unreached_b_test.go — the S82 GAP10 cards no earlier worker
// built though their seam is on develop (#6479).

const gap10bSphere = "a59bcd65-6b89-4232-b0f8-38c518111891"

func TestGap10bCardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		gap10bSphere: "The Mysterious Sphere",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

// gap10bSphereLinked puts cards owned by p into exile linked to the Sphere
// (CR 607.2a), as its Advertising ability does, and answers their IDs.
func gap10bSphereLinked(t *testing.T, g *game.Game, p *game.Player, sphere uuid.UUID, cards ...game.Card) []uuid.UUID {
	t.Helper()
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		var epoch int
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == sphere {
				epoch = c.ObjectEpoch
			}
		}
		for _, c := range cards {
			c.Owner, c.Controller = p.ID, p.ID
			p.Graveyard.PushTop(c)
			if err := g.ExileLinkedForEffect(game.ObjectRef{ID: sphere, Epoch: epoch}, c.InstanceID); err != nil {
				t.Fatalf("exile: %v", err)
			}
			ids = append(ids, c.InstanceID)
		}
	})
	return ids
}

func gap10bCard(name, typeLine, cost string, p, tough int) game.Card {
	c := game.NewCard(name, uuid.Nil)
	c.TypeLine, c.ManaCost = typeLine, cost
	if p > 0 || tough > 0 {
		c.Power, c.Toughness, c.PrintedPTKnown = p, tough, true
	}
	return c
}

// Advertising: {T} exiles the top card of your library linked to the
// Sphere, and you gain 1 life.
func TestGap10bMysteriousSphereAdvertisingExilesTheTopCardLinked(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	sphere := effectstest.PushCatalogPermanent(g, me.ID, "The Mysterious Sphere", "Legendary Artifact", gap10bSphere, false)
	top := effectstest.PushLibraryTopForTest(me, "Top Card")
	life := me.Life
	if err := effectstest.ActivateOn(t, g, me.ID, sphere, 0, uuid.Nil); err != nil {
		t.Fatalf("activate Advertising: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.Cmdr2S41InExile(g, top)
	if c == nil || c.ExiledWith.ID != sphere {
		t.Fatalf("the top card is not in exile linked to the Sphere: %+v", c)
	}
	if me.Life != life+1 {
		t.Errorf("life = %d, want %d", me.Life, life+1)
	}
	if err := effectstest.ActivateOn(t, g, me.ID, sphere, 0, uuid.Nil); err == nil {
		t.Error("Advertising was activated again while the Sphere is tapped")
	}
}

// Show, with only two cards exiled with the Sphere: the intervening "if"
// fails, so nothing triggers and nothing is asked (CR 603.4).
func TestGap10bMysteriousSphereShowNeedsThreeCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	sphere := effectstest.PushCatalogPermanent(g, me.ID, "The Mysterious Sphere", "Legendary Artifact", gap10bSphere, false)
	ids := gap10bSphereLinked(t, g, me, sphere,
		gap10bCard("Some Bolt", "Instant", "{R}", 0, 0),
		gap10bCard("Some Bear", "Creature — Bear", "{1}{G}", 2, 2))
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestTriggerPrompt(g, me.ID) != nil {
		t.Fatal("Show asked with only two cards exiled with the Sphere")
	}
	for _, id := range ids {
		if effectstest.Cmdr2S41InExile(g, id) == nil {
			t.Error("a linked card left exile")
		}
	}
}

// Show, with three cards exiled (a land, a creature and an instant): "yes"
// puts all three into the graveyard and copies only the two nonland ones.
// The creature copy cast for free gains haste and the end-step sacrifice;
// it is sacrificed at its controller's end step.
func TestGap10bMysteriousSphereShowCopiesTheNonlandCardsAndTheCreatureGainsHaste(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	sphere := effectstest.PushCatalogPermanent(g, me.ID, "The Mysterious Sphere", "Legendary Artifact", gap10bSphere, false)
	ids := gap10bSphereLinked(t, g, me, sphere,
		gap10bCard("Some Land", "Land", "", 0, 0),
		gap10bCard("Some Bear", "Creature — Bear", "{1}{G}", 2, 2),
		gap10bCard("Some Bolt", "Instant", "{R}", 0, 0))
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	for _, id := range ids {
		if !effectstest.InGraveyard(me, id) {
			t.Fatalf("a card exiled with the Sphere is in %q, want the graveyard", effectstest.E2Zone(g, id))
		}
	}
	if effectstest.ResolutionCastOfferFor(g, me.ID) == nil {
		t.Fatal("no free cast of the copies was offered")
	}
	names := map[string]bool{}
	for _, c := range effectstest.CardCopies(g) {
		names[c.Name] = true
	}
	if names["Some Land"] || !names["Some Bear"] || !names["Some Bolt"] {
		t.Fatalf("copies %v; want Some Bear and Some Bolt and no land", names)
	}
	bear := effectstest.CopyOf(t, g, "Some Bear")
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, bear.InstanceID, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast the Bear copy for free: %v", err)
	}
	effectstest.DeclineResolutionCast(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	toks := effectstest.TokensNamed(g, "Some Bear")
	if len(toks) != 1 {
		t.Fatalf("%d Some Bear tokens on the battlefield, want 1", len(toks))
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, toks[0].InstanceID, "haste") {
		t.Error("the creature cast this way has no haste")
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if len(effectstest.TokensNamed(g, "Some Bear")) != 0 {
		t.Error("the creature cast this way was not sacrificed at the beginning of the end step")
	}
}

// Show answered "no": the cards stay exiled with the Sphere and nothing is
// copied.
func TestGap10bMysteriousSphereShowDeclinedKeepsTheCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	sphere := effectstest.PushCatalogPermanent(g, me.ID, "The Mysterious Sphere", "Legendary Artifact", gap10bSphere, false)
	ids := gap10bSphereLinked(t, g, me, sphere,
		gap10bCard("Bolt A", "Instant", "{R}", 0, 0),
		gap10bCard("Bolt B", "Instant", "{R}", 0, 0),
		gap10bCard("Bolt C", "Instant", "{R}", 0, 0))
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	for _, id := range ids {
		if effectstest.Cmdr2S41InExile(g, id) == nil {
			t.Error("a linked card left exile after \"no\"")
		}
	}
	if len(effectstest.CardCopies(g)) != 0 {
		t.Error("copies were made after \"no\"")
	}
}
