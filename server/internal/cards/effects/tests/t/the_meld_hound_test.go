package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	meldHoundOracle = "4ebbb36e-a6d9-4f6b-aeb6-6a7d0de9fa4e"
	meldHoundAngel  = "4b7ac066-e5c7-43e6-9e7e-2739b24a905d" // Serra Angel
	meldHoundBears  = "14c8f55d-d177-4c25-a931-ebeb9e6062a0" // Grizzly Bears
)

func meldHoundHasKeyword(c game.Card, kw string) bool { return game.HasKeyword(&c, kw) }

// meldHoundTable puts The Meld Hound on my battlefield, a Serra Angel under
// an Island on top of my library, and Grizzly Bears in my hand.
func meldHoundTable(t *testing.T) (g *game.Game, me *game.Player, angel, island, bears uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[g.Turn.ActiveSeat]
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), OracleID: meldHoundOracle, Name: "The Meld Hound", TypeLine: "Legendary Creature — Dog",
		ManaCost: "{3}{U}{B}{R}", Power: 4, Toughness: 4, Owner: me.ID, Controller: me.ID,
	})
	angel, island, bears = uuid.New(), uuid.New(), uuid.New()
	me.Library.PushTop(game.Card{InstanceID: angel, OracleID: meldHoundAngel, Name: "Serra Angel", TypeLine: "Creature — Angel",
		ManaCost: "{3}{W}{W}", Colors: []string{"W"}, Power: 4, Toughness: 4, PrintedPTKnown: true,
		Keywords: []string{"Flying", "Vigilance"}, Owner: me.ID, Controller: me.ID})
	me.Library.PushTop(game.Card{InstanceID: island, Name: "Island", TypeLine: "Basic Land — Island", Owner: me.ID, Controller: me.ID})
	me.Hand.PushTop(game.Card{InstanceID: bears, OracleID: meldHoundBears, Name: "Grizzly Bears", TypeLine: "Creature — Bear",
		ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2, PrintedPTKnown: true, Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, bears, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the Bears: %v", err)
	}
	return g, me, angel, island, bears
}

// meldHoundResolveTrigger passes until the cast trigger has resolved and
// its new-name question is open.
func meldHoundResolveTrigger(t *testing.T, g *game.Game, me *game.Player) *game.PendingChoice {
	t.Helper()
	for i := 0; i < 8; i++ {
		if c := effectstest.ConfirmChoiceFor(g, me.ID); c != nil {
			return c
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	return nil
}

func TestS818TheMeldHoundIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(meldHoundOracle)
	if !ok || spec.Name != "The Meld Hound" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered %v: %+v", ok, spec)
	}
}

func TestS818TheMeldHoundMeldsAnExiledCreatureWithTheSpellAndNamesIt(t *testing.T) {
	g, me, angel, island, bears := meldHoundTable(t)
	c := meldHoundResolveTrigger(t, g, me)
	if c == nil {
		t.Fatal("no new-name question: the creature did not meld with the spell")
	}
	if !g.Exile.Contains(island) {
		t.Error("the Island passed over is not in exile")
	}
	if g.Exile.Contains(angel) || me.Library.Contains(angel) {
		t.Error("the Angel is not part of the spell")
	}
	if err := g.ResolveConfirm(c.ID, me.ID, true); err != nil {
		t.Fatalf("yes: %v", err)
	}
	name := effectstest.PendingOfKind(g, game.PendingChoiceCardName)
	if name == nil {
		t.Fatal("no name prompt")
	}
	if err := g.ResolveCardNameChoice(name.ID, me.ID, "Bearangel"); err != nil {
		t.Fatalf("name: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bears) {
		t.Fatal("the combined spell did not resolve onto the battlefield")
	}
	lc := effectstest.LayeredCard(t, g, bears)
	if lc.Name != "Bearangel" || game.HasName(lc, "Grizzly Bears") {
		t.Errorf("name %q, want only the new name", lc.Name)
	}
	if lc.Power != 6 || lc.Toughness != 6 || !lc.HasSubtype("Bear") || !lc.HasSubtype("Angel") {
		t.Errorf("combined creature %d/%d %q, want 6/6 Bear Angel", lc.Power, lc.Toughness, lc.TypeLine)
	}
	if !meldHoundHasKeyword(lc, "flying") || !meldHoundHasKeyword(lc, "vigilance") {
		t.Error("it lacks the Angel's abilities")
	}
	// Leaving the battlefield separates the two cards.
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(bears); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	if !me.Graveyard.Contains(bears) || !me.Graveyard.Contains(angel) {
		t.Fatal("the two cards did not both go to the graveyard")
	}
	for _, card := range me.Graveyard.Cards {
		if card.InstanceID == bears && (card.Name != "Grizzly Bears" || card.Power != 2 || card.Combined) {
			t.Errorf("the Bears card is %q %d/%d", card.Name, card.Power, card.Toughness)
		}
	}
}

func TestS818TheMeldHoundCombinedSpellCounteredSeparates(t *testing.T) {
	g, me, angel, _, bears := meldHoundTable(t)
	c := meldHoundResolveTrigger(t, g, me)
	if c == nil {
		t.Fatal("no new-name question")
	}
	if err := g.ResolveConfirm(c.ID, me.ID, false); err != nil {
		t.Fatalf("no: %v", err)
	}
	var spell game.Card
	g.ReadSnapshot(func() {
		for _, s := range g.Stack.Cards {
			if s.InstanceID == bears {
				spell = s
			}
		}
	})
	if !game.HasName(spell, "Grizzly Bears") || !game.HasName(spell, "Serra Angel") || spell.Power != 6 {
		t.Fatalf("the spell on the stack is %q %d/%d, want both names and 6/6", spell.Name, spell.Power, spell.Toughness)
	}
	g.WithWriteLock(func() {
		if err := g.CounterTargetForEffect(bears); err != nil {
			t.Fatalf("counter: %v", err)
		}
	})
	if !me.Graveyard.Contains(bears) || !me.Graveyard.Contains(angel) {
		t.Fatal("the countered spell's two cards are not both in the graveyard")
	}
	for _, card := range me.Graveyard.Cards {
		if card.InstanceID == bears && (card.Name != "Grizzly Bears" || card.Power != 2 || card.Combined || len(card.MergedFrom) != 0) {
			t.Errorf("the Bears card is %q %d/%d combined=%v", card.Name, card.Power, card.Toughness, card.Combined)
		}
	}
}

func TestS818TheMeldHoundSpellGoneLeavesTheCardInExile(t *testing.T) {
	g, me, angel, _, bears := meldHoundTable(t)
	g.WithWriteLock(func() {
		if err := g.CounterTargetForEffect(bears); err != nil {
			t.Fatalf("counter: %v", err)
		}
	})
	if c := meldHoundResolveTrigger(t, g, me); c != nil {
		t.Error("asked to name a spell that is gone")
	}
	if !g.Exile.Contains(angel) {
		t.Error("the exiled creature card did not stay in exile")
	}
}
