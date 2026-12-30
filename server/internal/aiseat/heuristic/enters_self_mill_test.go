package heuristic_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enters_self_mill_test.go covers #8375's Config.CastMillsKeepLibrary
// (enters_self_mill.go). `heuristic-without:CastMillsKeepLibrary` seats
// today's heuristic without it.

const chantLabel = "Cast Deadbridge Chant"

// chantBoard is data101's seed 10110301, round 14, made small: seat 0's
// precombat main with six lands, Deadbridge Chant in hand and `library`
// cards left. selfMills is what its enters row declares.
func chantBoard(t *testing.T, library, selfMills int) ([]legal.Move, protocol.GameView) {
	t.Helper()
	chant := protocol.CardView{InstanceID: cardID(40), Name: "Deadbridge Chant", TypeLine: "Enchantment", ManaCost: "{4}{B}{G}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{
			{Kind: "triggered", Label: "Mill ten cards", Enters: true},
			{Kind: "triggered", Label: "Return a random graveyard card"},
		}}
	if selfMills > 0 {
		chant.AbilityRows[0].Purpose = &protocol.PurposeView{SelfMills: selfMills}
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(19), withLibraryCount(library), withHand(chant)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(swamps(6, 40)...), withTurn(53, 0, "precombat_main"))
	return []legal.Move{passMove(0), castMove(t, 0, chant.InstanceID, chantLabel)}, v
}

func castMillsFree() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.CastMillsKeepLibrary = false })
}

// 10110301 r14: the Chant cast at a library of 7 milled it empty, and the
// seat lost to its next draw at 18 life.
func TestAnEntersMillKeepsTheLibrary(t *testing.T) {
	for _, tc := range []struct {
		library int
		want    string
	}{
		{7, "Pass priority"},
		{60, chantLabel},
	} {
		moves, v := chantBoard(t, tc.library, 10)
		if got := chosen(t, heuristic.New(), v, moves...); got != tc.want {
			t.Errorf("library %d: chose %q, want %q", tc.library, got, tc.want)
		}
	}
	moves, v := chantBoard(t, 7, 10)
	if got := chosen(t, castMillsFree(), v, moves...); got != chantLabel {
		t.Errorf("switch off: chose %q, want the old %q; the test no longer shows the difference", got, chantLabel)
	}
	// An enters row that declares no mill is cast as before.
	moves, v = chantBoard(t, 7, 0)
	if got := chosen(t, heuristic.New(), v, moves...); got != chantLabel {
		t.Errorf("no declared mill: chose %q, want %q", got, chantLabel)
	}
}

// A face-down cast sets off no enters trigger, so its mill is not read.
func TestAFaceDownCastIgnoresTheEntersMill(t *testing.T) {
	_, v := chantBoard(t, 7, 10)
	m := legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast, Label: "Cast Deadbridge Chant face down",
		Source: uuid.MustParse(cardID(40)),
		Params: mustJSON(t, map[string]any{"instance_id": cardID(40), "from_zone": "hand", "alternative_cost": "disguise"}),
	}
	in := input(0, v, passMove(0), m)
	for _, c := range heuristic.New().Rank(context.Background(), in) {
		if c.Index == 1 && strings.Contains(c.Reason, "#8375") {
			t.Errorf("face down: priced %+.2f %q, want no enters-mill refusal", c.Value, c.Reason)
		}
	}
}

// masterOfKeysBoard is data173's seed 17305027, round 22, made small:
// seat 0's draw step with The Master of Keys revealed by a granted miracle
// at X, `library` cards left. counted says whether its enters row declares
// its mill of twice X (#10208).
func masterOfKeysBoard(t *testing.T, library, x int, counted bool) ([]legal.Move, protocol.GameView) {
	t.Helper()
	keys := protocol.CardView{InstanceID: cardID(41), Name: "The Master of Keys", TypeLine: "Legendary Enchantment Creature — Horror",
		ManaCost: "{X}{W}{U}{B}", Power: 3, Toughness: 3, Abilities: []string{"flying"},
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		Purpose: &protocol.PurposeView{EntryCounters: &[]protocol.EntryCounterView{{Kind: "+1/+1", AmountIsX: true}}},
		AbilityRows: []protocol.AbilityRowView{
			{Kind: "triggered", Label: "Put X +1/+1 counters on it and mill twice X cards", Enters: true},
		}}
	if counted {
		keys.AbilityRows[0].Purpose = &protocol.PurposeView{SelfMillsCounted: "twice_cast_x"}
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(22), withLibraryCount(library), withHand(keys)), newSeat(1, withLife(9))},
		withBattlefield(swamps(6, 40)...), withTurn(85, 0, "precombat_main"))
	return []legal.Move{passMove(0), castXPermanentMove(t, keys.InstanceID, "Cast The Master of Keys", x)}, v
}

// 17305027 r22: X=20 from a library of 33 milled 40, and the seat lost to
// its next draw at 23 life.
func TestAnEntersMillCountedInXKeepsTheLibrary(t *testing.T) {
	for _, tc := range []struct {
		library, x int
		want       string
	}{
		{33, 20, "Pass priority"},
		{33, 3, "Cast The Master of Keys"},
	} {
		moves, v := masterOfKeysBoard(t, tc.library, tc.x, true)
		if got := chosen(t, heuristic.New(), v, moves...); got != tc.want {
			t.Errorf("library %d, X=%d: chose %q, want %q", tc.library, tc.x, got, tc.want)
		}
	}
	moves, v := masterOfKeysBoard(t, 33, 20, true)
	off := withConfig(func(c *heuristic.Config) { c.CastMillsCountX = false })
	if got := chosen(t, off, v, moves...); got != "Cast The Master of Keys" {
		t.Errorf("switch off: chose %q, want the old cast; the test no longer shows the difference", got)
	}
	// A row that declares no counted mill is cast as before.
	moves, v = masterOfKeysBoard(t, 33, 20, false)
	if got := chosen(t, heuristic.New(), v, moves...); got != "Cast The Master of Keys" {
		t.Errorf("no declared mill: chose %q, want the cast", got)
	}
}
