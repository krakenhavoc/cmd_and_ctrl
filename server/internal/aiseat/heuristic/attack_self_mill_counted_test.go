package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_self_mill_counted_test.go is #8706: the two attack self-mills
// #8654 could not declare. The Sabertooth Wizard mills its power
// (SelfMillsCounted source_power); Blight Titan's one "enters or attacks"
// row mills two, read both on its attack and, through own_entry, on its
// cast.

// sabertoothSwing is the bot's The Sabertooth Wizard at the given power
// against an opponent on 10 with no creature, the bot's library at lib.
func sabertoothSwing(t *testing.T, power, lib int) aiseat.Input {
	t.Helper()
	w := creature(cardID(1), 0, "The Sabertooth Wizard", power, 2)
	w.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "The Sabertooth Wizard — mill cards equal to its power",
		Purpose: &protocol.PurposeView{Fires: "self_attacks", SelfMillsCounted: "source_power"}}}
	view := newView([]protocol.PlayerView{newSeat(0, withLife(39), withLibraryCount(lib)), newSeat(1, withLife(10))},
		withBattlefield(w), withTurn(47, 0, "declare_attackers"))
	return input(0, view, passMove(0), attackMove(t, 0, w.InstanceID, 1))
}

func TestSabertoothMillsItsPower(t *testing.T) {
	attack := "Attack Seat1 with " + cardID(1)
	in := sabertoothSwing(t, 4, 4)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == attack {
		t.Errorf("the heuristic chose %q: a power-4 Wizard mills a library of 4 empty for 4 damage", got)
	}
	if got := chose(t, in, decide(t, attackMillsOut(), in)); got != attack {
		t.Errorf("with AttackMillsKeepLibrary off the heuristic chose %q; the test no longer shows the difference", got)
	}
	// The same library spares a power-1 Wizard's mill, and a full one any.
	for _, tc := range []struct{ power, lib int }{{1, 40}, {4, 40}} {
		in := sabertoothSwing(t, tc.power, tc.lib)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != attack {
			t.Errorf("power %d, library %d: chose %q, not the attack", tc.power, tc.lib, got)
		}
	}
}

// blightTitanRow is its one row as the catalog declares it.
func blightTitanRow() protocol.AbilityRowView {
	return protocol.AbilityRowView{Kind: "triggered", Label: "Blight Titan — mill two cards, then incubate X", OwnEntry: true,
		Purpose: &protocol.PurposeView{Fires: "self_attacks", SelfMills: 2}}
}

func TestBlightTitanAttackMillsKeepTheLibrary(t *testing.T) {
	bt := creature(cardID(1), 0, "Blight Titan", 6, 6, keywords("deathtouch"))
	bt.AbilityRows = []protocol.AbilityRowView{blightTitanRow()}
	view := newView([]protocol.PlayerView{newSeat(0, withLife(39), withLibraryCount(2)), newSeat(1, withLife(20))},
		withBattlefield(bt), withTurn(47, 0, "declare_attackers"))
	in := input(0, view, passMove(0), attackMove(t, 0, bt.InstanceID, 1))
	attack := "Attack Seat1 with " + cardID(1)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == attack {
		t.Errorf("the heuristic chose %q: Blight Titan mills a library of 2 empty for 6 damage", got)
	}
	if got := chose(t, in, decide(t, attackMillsOut(), in)); got != attack {
		t.Errorf("with AttackMillsKeepLibrary off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

func TestBlightTitanCastMillsKeepTheLibrary(t *testing.T) {
	board := func(library int) ([]legal.Move, protocol.GameView) {
		bt := protocol.CardView{InstanceID: cardID(40), Name: "Blight Titan", TypeLine: "Creature — Phyrexian Giant", ManaCost: "{4}{B}{B}",
			Power: 6, Toughness: 6, Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
			AbilityRows: []protocol.AbilityRowView{blightTitanRow()}}
		v := newView([]protocol.PlayerView{newSeat(0, withLife(19), withLibraryCount(library), withHand(bt)), newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(swamps(6, 40)...), withTurn(53, 0, "precombat_main"))
		return []legal.Move{passMove(0), castMove(t, 0, bt.InstanceID, "Cast Blight Titan")}, v
	}
	moves, v := board(2)
	if got := chosen(t, heuristic.New(), v, moves...); got != "Pass priority" {
		t.Errorf("library 2: chose %q; its enters mill takes the library empty", got)
	}
	if got := chosen(t, castMillsFree(), v, moves...); got != "Cast Blight Titan" {
		t.Errorf("switch off: chose %q; the test no longer shows the difference", got)
	}
	moves, v = board(40)
	if got := chosen(t, heuristic.New(), v, moves...); got != "Cast Blight Titan" {
		t.Errorf("library 40: chose %q, want the cast", got)
	}
}
