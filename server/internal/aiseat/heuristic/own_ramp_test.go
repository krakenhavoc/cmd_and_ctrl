package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_ramp_test.go is #8397's Config.CastWaitsForOwnRamp: a cast waits
// while the bot's own item that makes Treasures or untapped lands is on the
// stack.

// ownRampTable is ownSpellTable with the bot's own spell on the stack
// replaced by card s.
func ownRampTable(t *testing.T, s protocol.CardView) aiseat.Input {
	t.Helper()
	in := ownTriggerTable(t, false)
	in.View.Stack.Cards = []protocol.CardView{s}
	in.View.Stack.Count = 1
	in.View.StackItems = []protocol.StackItemView{{ID: "item-spell", Kind: "spell", Controller: s.Controller, SourceCardID: s.InstanceID}}
	return in
}

// rainOfRiches is the enchantment whose entry row makes two Treasures.
func rainOfRiches() protocol.CardView {
	s := spell(cardID(40), 0, "Rain of Riches", "{3}{R}{R}")
	s.TypeLine = "Enchantment"
	s.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create two Treasure tokens", Enters: true, EntersTreasures: 2}}
	return s
}

// rampSpell is the instant that puts two basic lands onto the battlefield
// untapped; with untapped false, a Rampant Growth whose land enters tapped.
func rampSpell(untapped bool) protocol.CardView {
	s := spell(cardID(41), 0, "Harrow", "{2}{G}")
	s.TypeLine = "Instant"
	s.Purpose = &protocol.PurposeView{Lands: 2, LandsUntapped: 2}
	if !untapped {
		s = spell(cardID(41), 0, "Rampant Growth", "{1}{G}")
		s.TypeLine = "Sorcery"
		s.Purpose = &protocol.PurposeView{Lands: 1}
	}
	return s
}

// Seed 1505001, turn 7, seat 3: with only its own Rain of Riches on the
// stack the bot lets it resolve; with the switch off it casts now.
func TestCastWaitsForTheBotsOwnTreasureSpell(t *testing.T) {
	in := ownRampTable(t, rainOfRiches())
	if got := chose(t, in, decide(t, ownStackPolicy(), in)); got != "Pass priority" {
		t.Errorf("with only its own Rain of Riches on the stack the heuristic chose %q, want to let it resolve", got)
	}
	c := ownStackConfig()
	c.CastWaitsForOwnRamp = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got == "Pass priority" {
		t.Errorf("with CastWaitsForOwnRamp off the heuristic passed; the test no longer shows the difference")
	}
}

// Its own Harrow holds the cast the same way.
func TestCastWaitsForTheBotsOwnUntappedLandSpell(t *testing.T) {
	in := ownRampTable(t, rampSpell(true))
	if got := chose(t, in, decide(t, ownStackPolicy(), in)); got != "Pass priority" {
		t.Errorf("with only its own Harrow on the stack the heuristic chose %q, want to let it resolve", got)
	}
	c := ownStackConfig()
	c.CastWaitsForOwnRamp = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got == "Pass priority" {
		t.Errorf("with CastWaitsForOwnRamp off the heuristic passed; the test no longer shows the difference")
	}
}

// A land that enters tapped adds nothing this turn, so it holds nothing.
func TestCastNotHeldForAnOwnTappedLandSpell(t *testing.T) {
	in := ownRampTable(t, rampSpell(false))
	if got := chose(t, in, decide(t, ownStackPolicy(), in)); got == "Pass priority" {
		t.Errorf("with its own Rampant Growth on the stack the heuristic passed; want the cast priced as before")
	}
}

// Treasures that would enter tapped (Kismet) hold nothing either.
func TestCastNotHeldForTreasuresThatEnterTapped(t *testing.T) {
	in := ownRampTable(t, rainOfRiches())
	kismet := permanent(cardID(50), "Kismet", "Enchantment")
	kismet.Owner, kismet.Controller = seatID(1).String(), seatID(1).String()
	kismet.AbilityRows = []protocol.AbilityRowView{{Kind: "static", TapsArtifacts: "opponents"}}
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, kismet)
	if got := chose(t, in, decide(t, ownStackPolicy(), in)); got == "Pass priority" {
		t.Errorf("with Kismet out and its own Rain of Riches on the stack the heuristic passed; want the cast priced as before")
	}
}

// After the Rain resolves its entry trigger is on the stack, and the cast
// waits for that too.
func TestCastWaitsForTheBotsOwnTreasureTrigger(t *testing.T) {
	in := ownTriggerTable(t, false)
	rain := permanent(cardID(40), "Rain of Riches", "Enchantment")
	rain.AbilityRows = rainOfRiches().AbilityRows
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, rain)
	in.View.StackItems = []protocol.StackItemView{{ID: "item-trigger", Kind: "triggered", Controller: rain.Controller, SourceCardID: rain.InstanceID,
		Label: "Rain of Riches — create two Treasure tokens", AbilityText: "When this enchantment enters, create two Treasure tokens."}}
	if got := chose(t, in, decide(t, ownStackPolicy(), in)); got != "Pass priority" {
		t.Errorf("with only its own Treasure trigger on the stack the heuristic chose %q, want to let it resolve", got)
	}
	c := ownStackConfig()
	c.CastWaitsForOwnRamp = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got == "Pass priority" {
		t.Errorf("with CastWaitsForOwnRamp off the heuristic passed; the test no longer shows the difference")
	}
}

// A Treasure trigger that is no entry row (Malcolm's combat damage) holds
// nothing: the strength suite's windfall-discarding-a-spare-land casts
// under two of them.
func TestCastNotHeldForACombatDamageTreasureTrigger(t *testing.T) {
	in := ownTriggerTable(t, false)
	src := permanent(cardID(40), "Malcolm, Alluring Scoundrel", "Legendary Creature — Siren Pirate")
	src.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "create a Treasure"}}
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, src)
	in.View.StackItems = []protocol.StackItemView{{ID: "item-trigger", Kind: "triggered", Controller: src.Controller, SourceCardID: src.InstanceID,
		Label: "Malcolm — create a Treasure"}}
	if got := chose(t, in, decide(t, ownStackPolicy(), in)); got == "Pass priority" {
		t.Errorf("with Malcolm's Treasure trigger on the stack the heuristic passed; want the cast priced as before")
	}
}
