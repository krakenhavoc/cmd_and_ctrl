package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_payoff_spell_test.go is #9284's Config.CastWaitsForOwnPayoffSpell: a
// cast waits while the bot's own permanent spell on the stack pays on it,
// or is a creature its team pump reaches.

func noOwnPayoffWait() *heuristic.Policy {
	c := ownStackConfig()
	c.CastWaitsForOwnPayoffSpell = false
	return heuristic.NewWithConfig(c)
}

// electrostaticField is a cast payoff on instants and sorceries of at
// least minMV: 1 damage to each opponent.
func electrostaticField(minMV int) protocol.CardView {
	s := spell(cardID(40), 0, "Electrostatic Field", "{1}{R}")
	s.TypeLine = "Creature — Wall"
	s.Power, s.Toughness = 0, 4
	s.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to each opponent",
		Purpose: &protocol.PurposeView{CastPayoff: &protocol.CastPayoffView{Spells: "instant_or_sorcery", MinManaValue: minMV, DamageEachOpponent: 1}}}}
	return s
}

// ownStackSpellTable is ownTriggerTable (Murder at an opponent's 6/6 in
// the bot's precombat main) with the bot's own spell s alone on the
// stack in place of the trigger.
func ownStackSpellTable(t *testing.T, s protocol.CardView) aiseat.Input {
	t.Helper()
	in := ownTriggerTable(t, false)
	in.View.Stack.Cards = []protocol.CardView{s}
	in.View.Stack.Count = 1
	in.View.StackItems = []protocol.StackItemView{{ID: "item-spell", Kind: "spell", Controller: s.Controller, SourceCardID: s.InstanceID}}
	return in
}

// Seed 2590205 turn 11: Lightning Bolt in response to the bot's own
// Electrostatic Field. With the switch the Field resolves first, so the
// cast sets it off; without it the removal went at once.
func TestCastWaitsForTheBotsOwnCastPayoff(t *testing.T) {
	in := ownStackSpellTable(t, electrostaticField(0))
	if got := chose(t, in, decide(t, ownStackPolicy(), in)); got != "Pass priority" {
		t.Errorf("with only its own Electrostatic Field on the stack the heuristic chose %q, want to let it resolve", got)
	}
	if got := chose(t, in, decide(t, noOwnPayoffWait(), in)); got == "Pass priority" {
		t.Errorf("with CastWaitsForOwnPayoffSpell off the heuristic passed; the test no longer shows the difference")
	}
}

// A payoff that would not pay on this cast holds nothing: Murder's mana
// value is 3, under a payoff on 4 or more.
func TestCastNotHeldForAnOwnPayoffItDoesNotSetOff(t *testing.T) {
	in := ownStackSpellTable(t, electrostaticField(4))
	if got := chose(t, in, decide(t, ownStackPolicy(), in)); got == "Pass priority" {
		t.Errorf("with its own payoff on 4+ mana value on the stack the heuristic passed over a 3-mana cast; want it cast as before")
	}
}

// Seed 2590107 turn 12: Return of the Wildspeaker's non-Human +3/+3 in
// response to the bot's own Craterhoof Behemoth. With the switch the
// Craterhoof resolves first and gets the +3/+3 too.
func TestTeamPumpWaitsForTheBotsOwnCreatureSpell(t *testing.T) {
	hoof := spell(cardID(40), 0, "Craterhoof Behemoth", "{5}{G}{G}{G}")
	hoof.TypeLine = "Creature — Beast"
	hoof.Power, hoof.Toughness = 5, 5
	var board []protocol.CardView
	for i := 0; i < 4; i++ {
		board = append(board, creature(cardID(20+i), 0, "Bear", 2, 2))
	}
	board = append(board, finisherForests(8, 60)...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(wildspeaker(cardID(1)))), newSeat(1, withLife(10))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"),
		withStack(hoof), withStackItems(protocol.StackItemView{ID: "item-hoof", Kind: "spell", Controller: hoof.Controller, SourceCardID: hoof.InstanceID}))
	in := input(0, v, passMove(0), wildspeakerPump(t, cardID(1)))
	if got := chose(t, in, decide(t, ownStackPolicy(), in)); got != "Pass priority" {
		t.Errorf("with only its own Craterhoof on the stack the heuristic chose %q, want to let it resolve before the pump", got)
	}
	if got := chose(t, in, decide(t, noOwnPayoffWait(), in)); got == "Pass priority" {
		t.Errorf("with CastWaitsForOwnPayoffSpell off the heuristic passed; the test no longer shows the difference")
	}
	// A Human creature spell is not reached by the non-Human pump.
	hoof.TypeLine = "Creature — Human Warrior"
	v.Stack.Cards = []protocol.CardView{hoof}
	in = input(0, v, passMove(0), wildspeakerPump(t, cardID(1)))
	if got := chose(t, in, decide(t, ownStackPolicy(), in)); got == "Pass priority" {
		t.Errorf("with its own Human creature spell on the stack the non-Human pump waited; want it priced as before")
	}
}
