package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// wayta_payoff_fighter_9898_test.go is fightDamagePayoff (#9898, data146,
// redone by stale2 on the row's declared damaged_payoff fact).
//
// Seed 14610400 T8 (lcc-veloci-ramp-tor) cut down: Wayta's row could make
// Wayta (1/5) fight the bot's own Pantlaza (4/4), which pays nothing, or
// Ranging Raptors fight Pantlaza. Ranging Raptors' enrage fires only when
// the Raptors are dealt damage (its row declares damaged_payoff), yet any
// enrage row on the board left every fight between the bot's own
// creatures at the flat +0.70, and Wayta fought Pantlaza.

const raptorsEnrage = "Enrage: search for a basic land card, onto the battlefield tapped"

func raptorsBoard(row protocol.AbilityRowView) (w, pantlaza, raptors protocol.CardView, cards []protocol.CardView) {
	raptors = creature(cardID(3), 0, "Ranging Raptors", 2, 3)
	raptors.AbilityRows = []protocol.AbilityRowView{row}
	w, pantlaza, cards = waytaBoard(raptors)
	return w, pantlaza, raptors, cards
}

func raptorsIn(cards []protocol.CardView, moves ...legal.Move) aiseat.Input {
	return input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(cards...), withTurn(8, 0, "precombat_main")),
		append([]legal.Move{passMove(0)}, moves...)...)
}

var raptorsRow = protocol.AbilityRowView{Kind: "triggered", Label: raptorsEnrage, DamagedPayoff: true}

// The seed's pick: a fight between Wayta and Pantlaza sets off nothing,
// so the bot passes. The same row without its declaration is read as
// before, as a payoff for any fight, and the bot fights: that is the
// seed's misplay.
func TestWaytaDoesNotFightPantlazaForAnotherCreaturesEnrage(t *testing.T) {
	w, pantlaza, _, cards := raptorsBoard(raptorsRow)
	in := raptorsIn(cards, waytaFight(t, w.InstanceID, w.InstanceID, w.Name, pantlaza.InstanceID, pantlaza.Name))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass: Ranging Raptors is not in the fight", got)
	}
	undeclared := raptorsRow
	undeclared.DamagedPayoff = false
	w, pantlaza, _, cards = raptorsBoard(undeclared)
	in = raptorsIn(cards, waytaFight(t, w.InstanceID, w.InstanceID, w.Name, pantlaza.InstanceID, pantlaza.Name))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Pass priority" {
		t.Errorf("with the row undeclared the heuristic passed too; the test shows nothing")
	}
}

// The Raptors in the fight keep the row's price: the enrage is the point.
func TestWaytaStillFightsWithTheEnrageCreature(t *testing.T) {
	w, _, raptors, cards := raptorsBoard(raptorsRow)
	in := raptorsIn(cards, waytaFight(t, w.InstanceID, w.InstanceID, w.Name, raptors.InstanceID, raptors.Name))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Pass priority" {
		t.Errorf("the heuristic passed on a fight that sets off Ranging Raptors' enrage")
	}
}

// A row about any creature of the bot's declares nothing and pays for
// every fight.
func TestWaytaStillFightsForABoardWideDamagePayoff(t *testing.T) {
	w, pantlaza, _, cards := raptorsBoard(protocol.AbilityRowView{Kind: "triggered", Label: "Whenever a creature you control is dealt damage, draw a card."})
	in := raptorsIn(cards, waytaFight(t, w.InstanceID, w.InstanceID, w.Name, pantlaza.InstanceID, pantlaza.Name))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Pass priority" {
		t.Errorf("the heuristic passed with a payoff for any of its creatures being dealt damage")
	}
}

// With FightRowsReadEnrage off the declaration is not read: the switch's
// baseline is unchanged.
func TestWaytaPayoffFighterIsUnderFightRowsReadEnrage(t *testing.T) {
	w, pantlaza, _, cards := raptorsBoard(protocol.AbilityRowView{Kind: "triggered", Label: "Whenever this creature is dealt damage, search for a basic land card.", DamagedPayoff: true})
	in := raptorsIn(cards, waytaFight(t, w.InstanceID, w.InstanceID, w.Name, pantlaza.InstanceID, pantlaza.Name))
	off := withConfig(func(c *heuristic.Config) { c.FightRowsReadEnrage = false })
	if got := chose(t, in, decide(t, off, in)); got == "Pass priority" {
		t.Errorf("with FightRowsReadEnrage off the heuristic passed; the baseline should keep the flat price")
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass: the declared enrage creature is not in the fight", got)
	}
}
