package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_power_payoff_test.go is #7804's
// Config.SacrificePickReadsPayoff: Altar of the Wretched's sacrifice pick
// reads the cards the sacrificed creature's power draws.

func altarOfTheWretched() protocol.CardView {
	a := artifact(cardID(1), 0, "Altar of the Wretched")
	withSacrificePayoff("Altar of the Wretched — you may sacrifice a nontoken creature, then draw and mill X",
		protocol.SacrificePayoffView{DrawsAtPower: true, MillsAtPower: true})(&a)
	return a
}

// altarPick is the Altar's sacrifice_choice over the options.
func altarPick(t *testing.T, v protocol.GameView, options ...protocol.CardView) aiseat.Input {
	t.Helper()
	withChoice(protocol.PendingChoiceView{
		ID: "altar", Kind: "sacrifice_choice", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
		Source: cardID(1), Reason: "Altar of the Wretched — sacrifice a nontoken creature", Options: options,
	})(&v)
	var moves []legal.Move
	for _, o := range options {
		moves = append(moves, choiceMove(t, 0, "altar", "sacrifice "+o.Name, map[string]any{"card_ids": []string{o.InstanceID}}))
	}
	return input(0, v, moves...)
}

// seed 795700204, turn 12: the Blood Rites seat, its hand empty, picks
// among Cruel Celebrant (1), Oathsworn Vampire (2), Fathom Fleet Captain
// (2) and Francisco, Fowl Marauder (0). It gave up Francisco and drew
// nothing.
func TestAltarOfTheWretchedSacrificesForCards(t *testing.T) {
	celebrant := creature(cardID(2), 0, "Cruel Celebrant", 1, 2)
	vampire := creature(cardID(3), 0, "Oathsworn Vampire", 2, 2)
	captain := creature(cardID(4), 0, "Fathom Fleet Captain", 2, 1)
	francisco := creature(cardID(5), 0, "Francisco, Fowl Marauder", 0, 1)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(altarOfTheWretched(), celebrant, vampire, captain, francisco),
		withTurn(12, 0, "precombat_main"))
	in := altarPick(t, v, celebrant, vampire, captain, francisco)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "sacrifice Francisco, Fowl Marauder" || got == "sacrifice Cruel Celebrant" {
		t.Errorf("the heuristic chose %q, want a 2-power creature for two cards", got)
	}
	off := heuristic.DefaultConfig()
	off.SacrificePickReadsPayoff = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "sacrifice Francisco, Fowl Marauder" {
		t.Errorf("with SacrificePickReadsPayoff off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// A library that the draw and its mill would empty is not a payoff: the
// 0-power pick is the one that keeps the bot alive.
func TestAltarOfTheWretchedDoesNotDeckItself(t *testing.T) {
	vampire := creature(cardID(3), 0, "Oathsworn Vampire", 2, 2)
	francisco := creature(cardID(5), 0, "Francisco, Fowl Marauder", 0, 1)
	seat := newSeat(0)
	seat.Library.Count = 3
	v := newView([]protocol.PlayerView{seat, newSeat(1)},
		withBattlefield(altarOfTheWretched(), vampire, francisco),
		withTurn(12, 0, "precombat_main"))
	in := altarPick(t, v, vampire, francisco)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "sacrifice Francisco, Fowl Marauder" {
		t.Errorf("the heuristic chose %q from a 3-card library: drawing and milling two each empties it", got)
	}
}

// A sacrifice_choice from a source with no declared payoff is priced as
// before.
func TestASacrificeChoiceWithoutAPayoffIsUnchanged(t *testing.T) {
	outlet := artifact(cardID(1), 0, "Some Altar")
	vampire := creature(cardID(3), 0, "Oathsworn Vampire", 2, 2)
	francisco := creature(cardID(5), 0, "Francisco, Fowl Marauder", 0, 1)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(outlet, vampire, francisco),
		withTurn(12, 0, "precombat_main"))
	in := altarPick(t, v, vampire, francisco)
	off := heuristic.DefaultConfig()
	off.SacrificePickReadsPayoff = false
	if on, was := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); on != was {
		t.Errorf("the switch changed an undeclared pick: %q, was %q", on, was)
	}
}
