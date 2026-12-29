package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// recurring_self_mill_test.go covers #10127's
// Config.CastRecurringMillsKeepLibrary (recurring_self_mill.go).

const covenantLabel = "Cast Demonic Covenant"

// covenantBoard is data166's seed 16603012, turn 16, made small: seat 0's
// precombat main with six Swamps, Demonic Covenant in hand and `library`
// cards left. selfMills is what its end-step row declares.
func covenantBoard(t *testing.T, library, selfMills int) ([]legal.Move, protocol.GameView) {
	t.Helper()
	cov := protocol.CardView{InstanceID: cardID(40), Name: "Demonic Covenant", TypeLine: "Kindred Enchantment — Demon", ManaCost: "{4}{B}{B}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{
			{Kind: "triggered", Label: "Whenever one or more Demons you control attack a player, you draw a card and lose 1 life"},
			{Kind: "triggered", Label: "At the beginning of your end step, create a 5/5 black Demon with flying, then mill two cards",
				Purpose: &protocol.PurposeView{Fires: "your_end_step", Tokens: 1, CreatureTokens: 1,
					CreatureTokenPower: 5, CreatureTokenToughness: 5, CreatureTokenKeywords: "flying", SelfMills: selfMills}},
		}}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(74), withLibraryCount(library), withHand(cov)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(swamps(6, 40)...), withTurn(61, 0, "precombat_main"))
	return []legal.Move{passMove(0), castMove(t, 0, cov.InstanceID, covenantLabel)}, v
}

// 16603012 turn 16 (library 7) and 16603008 turn 10 (library 12): the
// Covenant's end-step mill emptied the library and the seat lost to its
// next draw at 74 and at 21 life. At 60 cards it is cast.
func TestARecurringMillKeepsTheLibrary(t *testing.T) {
	for _, tc := range []struct {
		library int
		want    string
	}{
		{7, "Pass priority"},
		{12, "Pass priority"},
		{60, covenantLabel},
	} {
		moves, v := covenantBoard(t, tc.library, 2)
		if got := chosen(t, heuristic.New(), v, moves...); got != tc.want {
			t.Errorf("library %d: chose %q, want %q", tc.library, got, tc.want)
		}
	}
	for _, off := range []func(*heuristic.Config){
		func(c *heuristic.Config) { c.CastRecurringMillsKeepLibrary = false },
		func(c *heuristic.Config) { c.CastMillsKeepLibrary = false },
	} {
		moves, v := covenantBoard(t, 12, 2)
		if got := chosen(t, withConfig(off), v, moves...); got != covenantLabel {
			t.Errorf("switch off: chose %q, want the old %q; the test no longer shows the difference", got, covenantLabel)
		}
	}
	// A row that declares no mill is cast as before.
	moves, v := covenantBoard(t, 12, 0)
	if got := chosen(t, heuristic.New(), v, moves...); got != covenantLabel {
		t.Errorf("no declared mill: chose %q, want %q", got, covenantLabel)
	}
}
