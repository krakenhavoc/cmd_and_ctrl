package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_fish_brewer_test.go — S11-05 (#6479): "If another permanent entering
// the battlefield causes a triggered ability of a permanent you control to
// trigger, tap any number of Fish you control. That ability triggers an
// additional time for each Fish tapped this way."

const fishBrewerOracle = "5e5264df-4dd5-4068-b828-0b33ec4d4636"

func TestTheFishBrewerIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(fishBrewerOracle)
	if !ok {
		t.Fatal("The Fish Brewer is not registered")
	}
	if spec.Name != "The Fish Brewer" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

type fbTable struct {
	g      *game.Game
	me     *game.Player
	brewer uuid.UUID
	warden uuid.UUID
	fish   []uuid.UUID
}

func fbSetup(t *testing.T, fish int) fbTable {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	tb := fbTable{g: g, me: me}
	tb.brewer = effectstest.PushCatalogPermanent(g, me.ID, "The Fish Brewer", "Legendary Creature — Human Wizard", fishBrewerOracle, false)
	tb.warden = effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
	for range fish {
		tb.fish = append(tb.fish, effectstest.B12Creature(g, me.ID, "Pet Fish", "Creature — Fish", 1, 1))
	}
	return tb
}

func fbPrompt(g *game.Game) *game.PendingChoice {
	var out *game.PendingChoice
	g.WithWriteLock(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceChooseCards && c.PickThen == "engine/trigger-tap-extra" {
				cp := *c
				out = &cp
			}
		}
	})
	return out
}

// fbEnter puts a vanilla creature onto the battlefield under me: another
// permanent entering, which Soul Warden triggers on.
func fbEnter(t *testing.T, tb fbTable) {
	t.Helper()
	tb.g.WithWriteLock(func() {
		bear := game.Card{Name: "Bear", TypeLine: "Token Creature — Bear", Power: 2, Toughness: 2}
		if err := tb.g.CreateTokenForEffect(tb.me.ID, bear, 1); err != nil {
			t.Fatalf("create: %v", err)
		}
	})
}

func fbWardenItems(g *game.Game, warden uuid.UUID) int {
	n := 0
	for _, item := range g.StackMeta {
		if item != nil && item.Kind == game.StackItemTriggered && item.SourceCardID == warden {
			n++
		}
	}
	for _, item := range g.PendingTriggers {
		if item != nil && item.SourceCardID == warden {
			n++
		}
	}
	return n
}

func fbTapped(g *game.Game, id uuid.UUID) bool {
	c, ok := effectstest.BattlefieldCard(g, id)
	return ok && c.Tapped
}

// Two Fish tapped: Soul Warden's ability triggers three times, and the
// question held the batch until it was answered. The open question is a
// restore point.
func TestTheFishBrewerTappedFishAddInstances(t *testing.T) {
	tb := fbSetup(t, 2)
	before := tb.me.Life
	fbEnter(t, tb)
	c := fbPrompt(tb.g)
	if c == nil || c.Chooser != tb.me.ID || len(c.ChooseCards) != 2 || c.ChooseMin != 0 {
		t.Fatalf("no tap-any-number-of-Fish question: %+v", c)
	}
	if n := effectstest.TriggersOnStackFrom(tb.g, tb.warden); n != 0 {
		t.Fatalf("%d Soul Warden triggers on the stack before the Fish were chosen", n)
	}

	restored := effectstest.RestoreRoundTrip(t, tb.g, true)
	rc := fbPrompt(restored)
	if rc == nil || len(rc.ChooseCards) != 2 {
		t.Fatalf("the restored question: %+v", rc)
	}
	effectstest.AnswerChooseCards(t, restored, tb.me.ID, tb.fish...)
	if n := fbWardenItems(restored, tb.warden); n != 3 {
		t.Errorf("restored: %d Soul Warden instances, want 3", n)
	}

	effectstest.AnswerChooseCards(t, tb.g, tb.me.ID, tb.fish...)
	for _, f := range tb.fish {
		if !fbTapped(tb.g, f) {
			t.Error("a chosen Fish was not tapped")
		}
	}
	if n := fbWardenItems(tb.g, tb.warden); n != 3 {
		t.Fatalf("%d Soul Warden instances, want 3", n)
	}
	effectstest.PassPriorityAroundTable(t, tb.g)
	for i := 0; i < 3 && len(tb.g.StackMeta) > 0; i++ {
		effectstest.PassPriorityAroundTable(t, tb.g)
	}
	if got := tb.me.Life - before; got != 3 {
		t.Errorf("gained %d, want 3", got)
	}
}

// Tapping none adds nothing: the ability triggers once.
func TestTheFishBrewerNoFishTappedTriggersOnce(t *testing.T) {
	tb := fbSetup(t, 2)
	fbEnter(t, tb)
	if fbPrompt(tb.g) == nil {
		t.Fatal("no question")
	}
	effectstest.AnswerChooseCards(t, tb.g, tb.me.ID)
	if n := fbWardenItems(tb.g, tb.warden); n != 1 {
		t.Errorf("%d Soul Warden instances, want 1", n)
	}
	for _, f := range tb.fish {
		if fbTapped(tb.g, f) {
			t.Error("an unchosen Fish was tapped")
		}
	}
}

// With no untapped Fish nothing is asked; an opponent's permanent's trigger
// is not modified.
func TestTheFishBrewerAsksOnlyWithFishAndOnlyForYourPermanents(t *testing.T) {
	tb := fbSetup(t, 0)
	fbEnter(t, tb)
	if fbPrompt(tb.g) != nil {
		t.Fatal("asked with no Fish")
	}
	if n := fbWardenItems(tb.g, tb.warden); n != 1 {
		t.Errorf("%d Soul Warden instances, want 1", n)
	}

	tb2 := fbSetup(t, 1)
	opp := effectstest.OpponentOf(tb2.g)
	theirs := effectstest.PushCatalogPermanent(tb2.g, opp.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
	tb2.g.WithWriteLock(func() {
		bear := game.Card{Name: "Bear", TypeLine: "Token Creature — Bear", Power: 2, Toughness: 2}
		if err := tb2.g.CreateTokenForEffect(opp.ID, bear, 1); err != nil {
			t.Fatalf("create: %v", err)
		}
	})
	c := fbPrompt(tb2.g)
	if c == nil {
		t.Fatal("no question for my own Soul Warden")
	}
	effectstest.AnswerChooseCards(t, tb2.g, tb2.me.ID, tb2.fish...)
	if fbPrompt(tb2.g) != nil {
		t.Error("asked a second time (for the opponent's Soul Warden)")
	}
	if n := fbWardenItems(tb2.g, theirs); n != 1 {
		t.Errorf("the opponent's Soul Warden has %d instances, want 1", n)
	}
	if n := fbWardenItems(tb2.g, tb2.warden); n != 2 {
		t.Errorf("my Soul Warden has %d instances, want 2", n)
	}
}

// The Fish Brewer entering is not "another permanent": its own entry asks
// nothing, and its enters trigger makes an all-colours 1/1 Fish.
func TestTheFishBrewerOwnEntryAsksNothingAndMakesAFish(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
	effectstest.B12Creature(g, me.ID, "Pet Fish", "Creature — Fish", 1, 1)
	brewer := game.NewCard("The Fish Brewer", me.ID)
	brewer.OracleID, brewer.TypeLine, brewer.Power, brewer.Toughness = fishBrewerOracle, "Legendary Creature — Human Wizard", 4, 4
	me.Hand.PushTop(brewer)
	g.WithWriteLock(func() {
		if err := g.PutFromHandOntoBattlefieldKeyedForEffect(brewer.InstanceID, game.HandEntryOptions{Controller: me.ID}, game.KeyedTail{}); err != nil {
			t.Fatalf("put: %v", err)
		}
	})
	if fbPrompt(g) != nil {
		t.Fatal("The Fish Brewer's own entry asked")
	}
	for i := 0; i < 6; i++ {
		if effectstest.TriggerOrderPrompt(g) != nil {
			effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
		}
		if len(g.StackMeta) == 0 && len(g.PendingTriggers) == 0 {
			break
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	var found bool
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Fish" && c.IsToken() {
			found = true
			eff := c.Effective()
			if len(eff.Colors) != 5 || eff.Power != 1 || eff.Toughness != 1 {
				t.Errorf("Fish token %+v, want a 1/1 of all five colours", eff)
			}
		}
	}
	if !found {
		t.Error("no Fish token")
	}
}
