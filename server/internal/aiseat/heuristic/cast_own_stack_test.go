package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_own_stack_test.go is #6696's Config.CastWaitsForOwnStack: a cast
// waits while the stack holds only the bot's own items.

func castOnOwnStack() *heuristic.Policy {
	c := ownStackConfig()
	c.CastWaitsForOwnStack = false
	return heuristic.NewWithConfig(c)
}

// ownStackConfig is DefaultConfig with #6767's OpensAttackOnEmptyStack
// off. The Murder below is cast for the attack it opens, which since
// that switch waits for any item on the stack; these tests isolate
// which of the bot's own items hold every cast.
func ownStackConfig() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.OpensAttackOnEmptyStack = false
	return c
}

func ownStackPolicy() *heuristic.Policy { return heuristic.NewWithConfig(ownStackConfig()) }

// ownTriggerTable is the bot's precombat main with its own draw trigger
// on the stack (judged-033c5c40-2011-s0's Hydroid Krasis), Murder in
// hand and an opponent's 6/6 on the table. With theirs, an opponent's
// spell is on the stack above it.
func ownTriggerTable(t *testing.T, theirs bool) aiseat.Input {
	t.Helper()
	murder := spell(cardID(1), 0, "Murder", "{1}{B}{B}")
	murder.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	// A 6/6: removing the reach blocker opens a swing that clears
	// HoldOpensAttackMin (#6719), so the Murder is not held for that.
	krasis := creature(cardID(10), 0, "Hydroid Krasis", 6, 6, keywords("flying", "trample"))
	big := creature(cardID(20), 1, "Craterhoof Behemoth", 6, 6, keywords("reach"))
	items := []protocol.StackItemView{{ID: "item-trigger", Kind: "triggered", Controller: krasis.Controller, SourceCardID: krasis.InstanceID, Label: "Hydroid Krasis — draw half X cards"}}
	var stack []protocol.CardView
	if theirs {
		growth := spell(cardID(30), 1, "Rampant Growth", "{1}{G}")
		growth.TypeLine = "Sorcery"
		stack = append(stack, growth)
		items = append(items, protocol.StackItemView{ID: "item-growth", Kind: "spell", Controller: growth.Controller, SourceCardID: growth.InstanceID})
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(murder)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(append([]protocol.CardView{krasis, big}, manaLands(3, 0, 100)...)...),
		withStack(stack...), withStackItems(items...),
		withTurn(9, 0, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, murder.InstanceID, "Murder the Behemoth", cardTarget(big.InstanceID)))
}

// With only its own trigger on the stack the bot lets it resolve and
// keeps the cast for the window after; without the switch it cast.
func TestCastWaitsForTheBotsOwnTrigger(t *testing.T) {
	in := ownTriggerTable(t, false)
	if got := chose(t, in, decide(t, ownStackPolicy(), in)); got != "Pass priority" {
		t.Errorf("with only its own trigger on the stack the heuristic chose %q, want to let it resolve", got)
	}
	if got := chose(t, in, decide(t, castOnOwnStack(), in)); got == "Pass priority" {
		t.Errorf("with CastWaitsForOwnStack off the heuristic passed; the test no longer shows the difference")
	}
}

// An opponent's item on the stack is something to answer: the cast is
// priced as before.
func TestCastNotHeldWithAnOpponentsItem(t *testing.T) {
	in := ownTriggerTable(t, true)
	want := chose(t, in, decide(t, castOnOwnStack(), in))
	if got := chose(t, in, decide(t, ownStackPolicy(), in)); got != want {
		t.Errorf("with an opponent's spell on the stack the heuristic chose %q, want %q as with the switch off", got, want)
	}
}

// counted-sweep-5b90cd0c-1019-s1: an own trigger that neither adds mana
// nor draws (Havoc Eater's counters) does not hold the cast.
func TestCastNotHeldForAnOwnItemThatAddsNothing(t *testing.T) {
	in := ownTriggerTable(t, false)
	in.View.StackItems[0].Label = "Havoc Eater — goad up to one target creature, then put X +1/+1 counters on this creature"
	if got := chose(t, in, decide(t, ownStackPolicy(), in)); got == "Pass priority" {
		t.Errorf("with its own counters trigger on the stack the heuristic passed; want the cast priced as before")
	}
}

// #7015: the bot's own fetch land, cracked before the casts, is on the
// stack alone (583832c7's Prismatic Vista). Its search puts a land onto
// the battlefield, which changes the turn's mana as "add {" does, so the
// cast waits for it; with CastWaitsForOwnLandSearch off it did not.
func TestCastWaitsForTheBotsOwnFetch(t *testing.T) {
	in := ownTriggerTable(t, false)
	in.View.StackItems[0].Kind = "activated"
	in.View.StackItems[0].Label = "{T}, Pay 1 life, Sacrifice this land: Search your library for a basic land card, put it onto the battlefield, then shuffle."
	in.View.StackItems[0].AbilityText = in.View.StackItems[0].Label
	if got := chose(t, in, decide(t, ownStackPolicy(), in)); got != "Pass priority" {
		t.Errorf("with only its own fetch on the stack the heuristic chose %q, want to let it resolve", got)
	}
	c := ownStackConfig()
	c.CastWaitsForOwnLandSearch = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got == "Pass priority" {
		t.Errorf("with CastWaitsForOwnLandSearch off the heuristic passed; the test no longer shows the difference")
	}
	// A fetch land naming basic land types, Polluted Delta's.
	in.View.StackItems[0].Label = "{T}, Pay 1 life, Sacrifice Polluted Delta: Search your library for an Island or Swamp card, put it onto the battlefield, then shuffle."
	in.View.StackItems[0].AbilityText = ""
	if got := chose(t, in, decide(t, ownStackPolicy(), in)); got != "Pass priority" {
		t.Errorf("with only its own Polluted Delta on the stack the heuristic chose %q, want to let it resolve", got)
	}
}

// A search that puts a creature onto the battlefield is not a land
// search: the cast is priced as before.
func TestCastNotHeldForAnOwnCreatureSearch(t *testing.T) {
	in := ownTriggerTable(t, false)
	in.View.StackItems[0].Kind = "activated"
	in.View.StackItems[0].Label = "{2}, {T}, Sacrifice a creature: Search your library for a creature card with mana value equal to 1 plus the sacrificed creature's mana value, put that card onto the battlefield, then shuffle."
	if got := chose(t, in, decide(t, ownStackPolicy(), in)); got == "Pass priority" {
		t.Errorf("with its own creature search on the stack the heuristic passed; want the cast priced as before")
	}
}
