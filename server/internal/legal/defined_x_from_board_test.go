package legal_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// defined_x_from_board_test.go — #5458 (S82 seam defined-x-from-board).
// Reflecting Mirror's "X is twice the mana value of that spell" is priced
// off the spell the activation targets (CR 602.2b through 601.2c before
// 601.2f), so the enumerator prices each target on its own: a seat with two
// lands is offered the activation at a one-mana spell and not at a
// two-mana one.

const oracleReflectingMirror = "2fb505c6-3d28-4b83-9820-4b9db64c8304"

func activateMovesFor(moves []legal.Move, source uuid.UUID) []legal.Move {
	var out []legal.Move
	for _, m := range moves {
		if m.Kind == legal.KindActivate && m.Source == source {
			out = append(out, m)
		}
	}
	return out
}

func TestEnumeratorPricesReflectingMirrorPerTargetSpell(t *testing.T) {
	g := newTable(t)
	seat := g.Seats[g.Turn.ActiveSeat]
	clearHand(seat)
	advanceTo(t, g, game.StepPrecombatMain)
	mirror := battlefieldCard(g, seat, game.Card{Name: "Reflecting Mirror", TypeLine: "Artifact", ManaCost: "{4}", OracleID: oracleReflectingMirror})
	battlefieldCard(g, seat, basic("Island", "Island"))
	battlefieldCard(g, seat, basic("Island", "Island"))
	cheap := handCard(seat, game.Card{Name: "Cheap Shot", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleBolt, Layout: "normal"})
	dear := handCard(seat, game.Card{Name: "Dear Shot", TypeLine: "Instant", ManaCost: "{1}{R}", OracleID: oracleBolt, Layout: "normal"})
	at := []game.TargetRef{{Kind: game.TargetPlayer, ID: seat.ID}}
	for _, id := range []uuid.UUID{cheap, dear} {
		seat.ManaPool.AddMana(game.ManaToken{Color: "R"}, game.ManaToken{Color: "C"})
		if err := g.CastSpell(seat.ID, id, game.CastSpellParams{Targets: at}); err != nil {
			t.Fatalf("cast: %v", err)
		}
	}
	seat.ManaPool.EmptyPool()
	moves := activateMovesFor(legal.EnumerateFor(g, seat.ID), mirror)
	var atCheap, atDear int
	for _, m := range moves {
		switch {
		case strings.Contains(string(m.Params), cheap.String()):
			atCheap++
		case strings.Contains(string(m.Params), dear.String()):
			atDear++
		}
	}
	if atCheap == 0 {
		t.Errorf("no activation at the one-mana spell ({2}): %v", labels(moves))
	}
	if atDear != 0 {
		t.Errorf("an activation at the two-mana spell ({4}) with two lands: %v", labels(moves))
	}
	dispatchAll(t, g, seat.ID, moves)
}
