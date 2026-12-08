package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardsx "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/x"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// yixlid_jailer_test.go — S82 GAP9 seam S9-16 (#6479): "Cards in
// graveyards lose all abilities", read by every graveyard door.

const (
	yixlidAnger      = "eaabd151-2160-4bff-82c0-3fa88659be98"
	yixlidThinkTwice = "fa85c5a2-8e83-4624-a35a-a0bbf17ecbb4"
)

func yixlidPush(g *game.Game, p *game.Player) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Yixlid Jailer", TypeLine: "Creature — Zombie Wizard", ManaCost: "{1}{B}",
		OracleID: cardsx.YixlidJailerOracle, Owner: p.ID, Controller: p.ID, Power: 2, Toughness: 1,
	})
}

func TestYixlidJailerIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(cardsx.YixlidJailerOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered=%v completeness=%s caveats=%v", ok, spec.Completeness, spec.Caveats)
	}
}

// A graveyard trigger: Bloodghast's landfall does not trigger from a
// graveyard while the Jailer is out — an opponent's Jailer too.
func TestYixlidJailerSilencesGraveyardTriggers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	yixlidPush(g, opp)
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Bloodghast", TypeLine: "Creature — Vampire Spirit",
			OracleID: effectstest.BloodghastOracle, Power: 2, Toughness: 1, Owner: me.ID})
	})
	g.BumpLayerVersionForTest()
	effectstest.PlayLandFromHand(t, g, "Swamp", "")
	if c := effectstest.AssistCardTriggerPrompt(g, me.ID); c != nil {
		t.Fatal("Bloodghast's landfall triggered from a graveyard under Yixlid Jailer")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InZone(me.Graveyard, id) {
		t.Error("Bloodghast left the graveyard")
	}
}

// A graveyard static: Anger gives no haste.
func TestYixlidJailerSilencesGraveyardStatics(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Mountain", TypeLine: "Basic Land — Mountain", Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Anger", TypeLine: "Creature — Incarnation", OracleID: yixlidAnger, Power: 2, Toughness: 2, Owner: me.ID})
	})
	g.BumpLayerVersionForTest()
	if !effectstest.BearHasKeyword(t, g, bear, "haste") {
		t.Fatal("control: Anger gave no haste without the Jailer")
	}
	jailer := yixlidPush(g, me)
	if effectstest.BearHasKeyword(t, g, bear, "haste") {
		t.Error("Anger gave haste from a graveyard under Yixlid Jailer")
	}
	// It ends when the Jailer leaves the battlefield.
	g.WithWriteLock(func() { _, _ = g.Battlefield.Remove(jailer) })
	g.BumpLayerVersionForTest()
	if !effectstest.BearHasKeyword(t, g, bear, "haste") {
		t.Error("Anger stayed silenced after the Jailer left")
	}
}

// The card's own way out of the graveyard: Think Twice's flashback.
func TestYixlidJailerSilencesTheCardsOwnGraveyardCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	yixlidPush(g, me)
	id := effectstest.SeedGraveyardCard(t, g, "Think Twice", "Instant", yixlidThinkTwice)
	effectstest.FloatMana(t, g, me, "{U}{U}{U}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{FromZone: "graveyard", AlternativeCost: "flashback", Strict: true}); err == nil {
		t.Error("Think Twice was flashed back under Yixlid Jailer")
	}
	if !effectstest.InZone(me.Graveyard, id) {
		t.Error("Think Twice left the graveyard")
	}
}

// Dredge: Life from the Loam offers no dredge; the draw is a draw.
func TestYixlidJailerSilencesDredge(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	p := g.Seats[1]
	yixlidPush(g, g.Seats[0])
	loam := effectstest.GyCardWithOracle(p, "Life from the Loam", "Sorcery", effectstest.G3LifeFromLoamOracle)
	g.BumpLayerVersionForTest()
	libBefore := p.Library.Size()
	_ = g.DrawCard(p.ID)
	if c := effectstest.PendingOfKind(g, game.PendingChoiceTriggerPrompt); c != nil {
		t.Fatalf("a dredge prompt opened under Yixlid Jailer: %+v", c)
	}
	if effectstest.ZoneHas(p.Hand, loam) || p.Library.Size() != libBefore-1 {
		t.Errorf("Loam in hand: %v, library %d want %d", effectstest.ZoneHas(p.Hand, loam), p.Library.Size(), libBefore-1)
	}
}

// A graveyard activation: Purple Pentapus offers no row from a graveyard.
func TestYixlidJailerSilencesGraveyardActivations(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.GyCardWithOracle(me, "Purple Pentapus", "Creature — Octopus Starfish", "37d2e83d-f5fd-48d2-b091-3c9167522530")
	g.BumpLayerVersionForTest()
	if rows, _ := effectstest.ZgRows(g, id); len(rows) == 0 {
		t.Fatal("control: Purple Pentapus has no graveyard row without the Jailer")
	}
	yixlidPush(g, g.Seats[1])
	if rows, _ := effectstest.ZgRows(g, id); len(rows) != 0 {
		t.Errorf("Purple Pentapus has rows %v in a graveyard under Yixlid Jailer", effectstest.ZgLabels(rows))
	}
}

// Grist's "as long as Grist isn't on the battlefield, it's a 1/1 Insect
// creature" is its own static: in a graveyard under the Jailer, Grist is
// not a creature card. In a hand it still is.
func TestYixlidJailerTakesGristsOffBattlefieldSentenceInAGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	yixlidPush(g, g.Seats[1])
	grave := effectstest.GyCardWithOracle(me, "Grist, the Hunger Tide", "Legendary Planeswalker — Grist", "0efb0d7e-dea0-4817-a243-15066e9ef333")
	hand := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: hand, Name: "Grist, the Hunger Tide", TypeLine: "Legendary Planeswalker — Grist",
			OracleID: "0efb0d7e-dea0-4817-a243-15066e9ef333", Owner: me.ID, Controller: me.ID})
	})
	g.BumpLayerVersionForTest()
	var inGrave, inHand bool
	g.ReadSnapshot(func() {
		c, _ := g.LookupCardForEffect(grave)
		inGrave = c.IsCreature()
		h, _ := g.LookupCardForEffect(hand)
		inHand = h.IsCreature()
	})
	if inGrave {
		t.Error("Grist is a creature card in a graveyard under Yixlid Jailer")
	}
	if !inHand {
		t.Error("Grist in a hand lost its sentence")
	}
}
