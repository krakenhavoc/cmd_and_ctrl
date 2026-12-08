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
		gap10bOglor:  "Oglor, Devoted Assistant",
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

// --- Oglor, Devoted Assistant ------------------------------------------------

const gap10bOglor = "8a8213c6-c8b1-40b6-8290-7f2e33c10fc1"

// gap10bOglorTable is Oglor on the active player's battlefield in a main
// phase, with a creature card on top of their library.
func gap10bOglorTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Oglor, Devoted Assistant", "Legendary Creature — Homunculus", gap10bOglor, false)
	bear := effectstest.PushLibraryTyped(me, "Milled Bear", "Creature — Bear")
	return g, me, bear
}

func gap10bZombies(g *game.Game, owner uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range effectstest.TokensNamed(g, "Zombie") {
		if c.Controller == owner {
			out = append(out, c)
		}
	}
	return out
}

// A creature card milled into your graveyard perpetually gains the Zombie
// trigger; exiled from the graveyard, it makes one tapped 2/2 black Zombie
// for its owner (CR 603.10a: the trigger looks back at the graveyard).
func TestGap10bOglorMilledCreatureMakesAZombieWhenExiledFromTheGraveyard(t *testing.T) {
	g, me, bear := gap10bOglorTable(t)
	g.WithWriteLock(func() {
		if err := g.MillNForEffect(me.ID, 1); err != nil {
			t.Fatalf("mill: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InGraveyard(me, bear) {
		t.Fatal("the creature card was not milled")
	}
	if n := len(gap10bZombies(g, me.ID)); n != 0 {
		t.Fatalf("%d Zombies before the card left the graveyard", n)
	}
	g.WithWriteLock(func() {
		if err := g.ExileCardForEffect(bear); err != nil {
			t.Fatalf("exile: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	z := gap10bZombies(g, me.ID)
	if len(z) != 1 {
		t.Fatalf("%d Zombies after the card left the graveyard, want 1", len(z))
	}
	if !z[0].Tapped || z[0].Power != 2 || z[0].Toughness != 2 || len(z[0].Colors) != 1 || z[0].Colors[0] != "B" {
		t.Errorf("Zombie token = %+v, want a tapped 2/2 black Zombie", z[0])
	}
}

// Reanimated from the graveyard, the card triggers exactly once: the
// battlefield walk does not also fire the granted graveyard row.
func TestGap10bOglorReanimatedCreatureMakesOneZombie(t *testing.T) {
	g, me, bear := gap10bOglorTable(t)
	g.WithWriteLock(func() {
		if err := g.MillNForEffect(me.ID, 1); err != nil {
			t.Fatalf("mill: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() {
		if err := g.ReturnFromGraveyardForEffect(bear, game.ZoneBattlefield); err != nil {
			t.Fatalf("return: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardByID(g, bear) == nil {
		t.Fatal("the card was not returned to the battlefield")
	}
	if n := len(gap10bZombies(g, me.ID)); n != 1 {
		t.Fatalf("%d Zombies after the card was reanimated, want 1", n)
	}
	// The perpetual grant stays with the card: back in the graveyard and
	// out again, it fires again.
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(bear); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(gap10bZombies(g, me.ID)); n != 1 {
		t.Fatalf("%d Zombies after the creature died, want still 1", n)
	}
	g.WithWriteLock(func() {
		if err := g.ReturnFromGraveyardForEffect(bear, game.ZoneHand); err != nil {
			t.Fatalf("return to hand: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(gap10bZombies(g, me.ID)); n != 2 {
		t.Fatalf("%d Zombies after the card left the graveyard again, want 2", n)
	}
}

// A noncreature card milled, and a creature that dies (from the
// battlefield, not a library or hand), gain nothing.
func TestGap10bOglorIgnoresNoncreaturesAndDeaths(t *testing.T) {
	g, me, bear := gap10bOglorTable(t)
	g.WithWriteLock(func() {
		if err := g.MillNForEffect(me.ID, 1); err != nil {
			t.Fatalf("mill: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.ExileCardForEffect(bear) })
	effectstest.PassPriorityAroundTable(t, g)
	base := len(gap10bZombies(g, me.ID))

	sorcery := effectstest.PushLibraryTyped(me, "Milled Sorcery", "Sorcery")
	g.WithWriteLock(func() { _ = g.MillNForEffect(me.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.ExileCardForEffect(sorcery) })
	effectstest.PassPriorityAroundTable(t, g)

	dier := effectstest.B12Creature(g, me.ID, "Dying Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(dier) })
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.ExileCardForEffect(dier) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(gap10bZombies(g, me.ID)); n != base {
		t.Fatalf("%d Zombies, want %d: a noncreature or a dead creature gained the trigger", n, base)
	}
}

// At the beginning of your upkeep: look at the top two, put the chosen one
// into the graveyard, and the other stays on top.
func TestGap10bOglorUpkeepPutsOneOfTheTopTwoIntoTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.PushCatalogPermanent(g, me.ID, "Oglor, Devoted Assistant", "Legendary Creature — Homunculus", gap10bOglor, false)
	second := effectstest.PushLibraryTyped(me, "Second Card", "Sorcery")
	top := effectstest.PushLibraryTyped(me, "Top Card", "Instant")
	effectstest.AdvanceToUpkeepOfSeat(t, g, seat)
	for i := 0; i < 8 && effectstest.ChooseCardsChoiceFor(g, me.ID) == nil; i++ {
		if err := g.PassPriority(); err != nil {
			break
		}
	}
	effectstest.AnswerChooseCards(t, g, me.ID, second)
	if !effectstest.InGraveyard(me, second) {
		t.Fatal("the chosen card is not in the graveyard")
	}
	if n := len(me.Library.Cards); n == 0 || me.Library.Cards[n-1].InstanceID != top {
		t.Error("the other card is not still on top of the library")
	}
}
