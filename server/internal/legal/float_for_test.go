package legal_test

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// own-pool (#10161, ADR 0254): Options.FloatSpareFor names the card cast
// next, and every cast move of another card carries it as `float_for`.
// The named card's own cast doesn't, a move list without the option
// carries none, and every move it shaped is one the engine accepts.
func TestFloatSpareForStampsEveryOtherCast(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	bear := handCard(active, creature("Grizzly Bears", "{1}{G}", 2, 2))
	elf := handCard(active, creature("Elvish Mystic", "{G}", 1, 1))
	battlefieldCard(g, active, basic("Forest", "Forest"))
	battlefieldCard(g, active, basic("Forest", "Forest"))
	advanceTo(t, g, game.StepPrecombatMain)

	floatFor := func(m legal.Move) string {
		t.Helper()
		var p struct {
			FloatFor string `json:"float_for"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatal(err)
		}
		return p.FloatFor
	}
	casts := func(moves []legal.Move, src uuid.UUID) []legal.Move {
		var out []legal.Move
		for _, m := range moves {
			if m.Source == src && m.Type == legal.TypeCastSpell {
				out = append(out, m)
			}
		}
		if len(out) == 0 {
			t.Fatalf("no cast of %v offered: %v", src, labels(moves))
		}
		return out
	}
	for _, m := range casts(legal.EnumerateFor(g, active.ID), elf) {
		if got := floatFor(m); got != "" {
			t.Errorf("without the option: float_for %q", got)
		}
	}
	moves := legal.EnumerateForWithOptions(g, active.ID, legal.Options{FloatSpareFor: bear})
	for _, m := range casts(moves, elf) {
		if got := floatFor(m); got != bear.String() {
			t.Errorf("the Mystic's cast: float_for %q, want the Bears %v", got, bear)
		}
		if err := actions.Dispatch(g.Clone(), actions.Action{Type: actions.Type(m.Type), Player: active.ID, Caller: active.ID, Params: m.Params}); err != nil {
			t.Errorf("an offered cast with float_for was refused: %v", err)
		}
	}
	for _, m := range casts(moves, bear) {
		if got := floatFor(m); got != "" {
			t.Errorf("the Bears' own cast: float_for %q", got)
		}
	}
}
