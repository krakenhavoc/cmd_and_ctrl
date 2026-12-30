package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_miirym_9992_test.go — #9992 (trig148, seed 248108
// T9, T10): Miirym, Sentinel Wyrm's "Whenever another nontoken Dragon you
// control enters, create a token that's a copy of it, except the token
// isn't legendary" was a closure, so beside the entering Dragon's own
// Treasures (and Ganax's) the batch asked "The game can't yet compare
// Miirym, Sentinel Wyrm's trigger with the others". It now declares a
// token copy of the entered permanent. Beside a counter on each creature
// you control (Cathars' Crusade) the order still shows: the copy made
// first gets the original's counter too.

const (
	t9992Miirym     = "880fcf86-e6a9-482c-b91d-750f293127b2"
	t9992Rapacious  = "0944ec2e-1dd9-459f-8f1d-667242cf52fe"
	t9992Ganax      = "a3112971-3af4-46e8-b2d6-a8759b39d0d1"
	t9992Crusade    = "cc65ac73-5bef-4ecb-ad8e-39199084c027"
	t9992DragonLine = "Creature — Dragon"
)

func TestMiirymDeclaresACopyOfTheEnteredDragon(t *testing.T) {
	found := false
	for _, r := range game.CatalogTriggers(t9992Miirym) {
		for _, s := range r.Footprint {
			if s.Kind == game.FootprintCreateTokenCopyOfEntered && s.TokenNotLegendary {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("no Miirym row declares a non-legendary token copy of the entered Dragon")
	}
}

// t9992DragonEnters puts Miirym and the named permanents under me, then
// Rapacious Dragon onto the battlefield, and returns the first order
// prompt.
func t9992DragonEnters(t *testing.T, cards ...[3]string) (*game.Game, *game.Player, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Miirym, Sentinel Wyrm", "Legendary Creature — Dragon Spirit", t9992Miirym, false)
	for _, c := range cards {
		effectstest.PushCatalogPermanent(g, me.ID, c[0], c[1], c[2], false)
	}
	effectstest.EnterFromHand(t, g, me.ID, "Rapacious Dragon", t9992DragonLine, t9992Rapacious)
	return g, me, effectstest.SettleUntilOrderPrompt(t, g)
}

// t9992Count counts my battlefield's cards named name, and how many of
// them are tokens.
func t9992Count(g *game.Game, me *game.Player, name string) (all, tokens int) {
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == name {
			all++
			if c.IsToken() {
				tokens++
			}
		}
	}
	return all, tokens
}

func TestMiirymBesideTheDragonsTreasuresDoesNotAsk(t *testing.T) {
	g, me, first := t9992DragonEnters(t)
	if first != nil {
		t.Fatalf("Miirym beside Rapacious Dragon's Treasures asked: %q", first.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if all, tokens := t9992Count(g, me, "Rapacious Dragon"); all != 2 || tokens != 1 {
		t.Errorf("%d Rapacious Dragons (%d tokens), want the card and one copy", all, tokens)
	}
	if all, _ := t9992Count(g, me, "Treasure"); all != 4 {
		t.Errorf("%d Treasures, want 4: two from the Dragon, two from its copy", all)
	}
}

// Ganax sees the copy, a Dragon, enter, so the reactor rule still asks
// (#9791's class: the copy's Ganax trigger goes on the stack partway
// through). It doesn't ask because Miirym is undescribed.
func TestMiirymBesideGanaxAsksOnlyForGanax(t *testing.T) {
	_, _, first := t9992DragonEnters(t, [3]string{"Ganax, Astral Hunter", "Legendary Creature — Dragon", t9992Ganax})
	if first != nil && strings.Contains(first.TriggerOrderWhy, "can't yet compare Miirym") {
		t.Fatalf("asked because Miirym is undescribed: %q", first.TriggerOrderWhy)
	}
}

// A legendary Dragon's copy isn't legendary, so no legend rule choice
// follows, and it is still described.
func TestMiirymCopiesALegendaryDragonWithoutTheSupertype(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Miirym, Sentinel Wyrm", "Legendary Creature — Dragon Spirit", t9992Miirym, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
	effectstest.EnterFromHand(t, g, me.ID, "Ganax, Astral Hunter", "Legendary Creature — Dragon", t9992Ganax)
	if first := effectstest.SettleUntilOrderPrompt(t, g); first != nil && strings.Contains(first.TriggerOrderWhy, "can't yet compare Miirym") {
		t.Fatalf("asked because Miirym is undescribed: %q", first.TriggerOrderWhy)
	}
	for i := 0; i < 64 && (len(g.PendingChoices) > 0 || !effectstest.StackFullyEmpty(g)); i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			if c.Kind != game.PendingChoiceTriggerOrder {
				t.Fatalf("a %q prompt opened: %q", c.Kind, c.Reason)
			}
			if err := g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs); err != nil {
				t.Fatalf("order: %v", err)
			}
			continue
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass: %v", err)
		}
	}
	var copyID uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Ganax, Astral Hunter" && c.IsToken() {
			copyID = c.InstanceID
			if strings.Contains(c.TypeLine, "Legendary") {
				t.Errorf("the copy is %q, want it not legendary", c.TypeLine)
			}
		}
	}
	if copyID == uuid.Nil {
		t.Fatal("Miirym made no copy of Ganax")
	}
}

// Cathars' Crusade puts a counter on each creature I control: with the
// copy made first the copy gets the original Crusade trigger's counter
// too. The batch still asks, and not because Miirym is undescribed.
func TestMiirymBesideCatharsCrusadeStillAsks(t *testing.T) {
	_, _, first := t9992DragonEnters(t, [3]string{"Cathars' Crusade", "Enchantment", t9992Crusade})
	if first == nil {
		t.Fatal("Miirym beside Cathars' Crusade did not ask")
	}
	if strings.Contains(first.TriggerOrderWhy, "can't yet compare Miirym") {
		t.Errorf("asked because Miirym is undescribed: %q", first.TriggerOrderWhy)
	}
}
