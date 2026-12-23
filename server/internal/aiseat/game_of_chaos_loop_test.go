package aiseat_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// game_of_chaos_loop_test.go — #7369: seed 90302 stalled because the
// heuristic answered every "Game of Chaos — flip again?" yes, the caster
// after a win and the target after a loss, so the chain never ended. The
// question carries decline_ends_loop, and the heuristic declines it: the
// chain is one flip and one "stop", whoever is asked.

const oracleGameOfChaosBot = "b6756608-a618-4e26-a090-ea8fc992def1"

func TestHeuristicStopsAGameOfChaosChain(t *testing.T) {
	for seed := uint64(1); seed <= 6; seed++ {
		g := newSettledTable(t, seed)
		advanceToStep(t, g, game.StepPrecombatMain)
		a := g.Seats[g.Turn.ActiveSeat]
		b := g.Seats[1-g.Turn.ActiveSeat]
		c := game.NewCard("Game of Chaos", uuid.Nil)
		c.TypeLine, c.ManaCost, c.OracleID = "Sorcery", "{R}{R}{R}", oracleGameOfChaosBot
		id := tbHandCard(g, a, c)
		if err := g.AddManaForEffect(a.ID, uuid.Nil, "{R}{R}{R}"); err != nil {
			t.Fatal(err)
		}
		if err := g.CastSpell(a.ID, id, game.CastSpellParams{
			Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: b.ID}},
		}); err != nil {
			t.Fatalf("seed %d: cast Game of Chaos: %v", seed, err)
		}
		sum := a.Life + b.Life
		pol := heuristic.New()
		var taken []string
		for step := 0; ; step++ {
			if !owesChoice(g, a.ID) && !owesChoice(g, b.ID) {
				if chStackEmpty(g) {
					break
				}
				if err := g.PassPriority(); err != nil {
					t.Fatalf("seed %d step %d: pass: %v", seed, step, err)
				}
				continue
			}
			seat := a.ID
			if owesChoice(g, b.ID) {
				seat = b.ID
			}
			if step >= 12 {
				t.Fatalf("seed %d: the Game of Chaos chain did not end in 12 steps: %v", seed, taken)
			}
			moves := legal.EnumerateFor(g, seat)
			if len(moves) == 0 {
				t.Fatalf("seed %d step %d: a seat owes a choice and was offered nothing: %s", seed, step, openChoices(g, seat))
			}
			d, err := pol.Decide(context.Background(), aiseat.Input{
				View: protocol.ViewOfGameFor(g, seat.String()), Seat: seat, Moves: moves,
			})
			if err != nil || d.Index < 0 || d.Index >= len(moves) {
				t.Fatalf("seed %d step %d: decision %+v, err %v", seed, step, d, err)
			}
			mv := moves[d.Index]
			if err := actions.Dispatch(g, actions.Action{
				Type: actions.Type(mv.Type), Player: mv.Player, Caller: seat, Params: mv.Params,
			}); err != nil {
				t.Fatalf("seed %d step %d: the engine refused %q: %v", seed, step, mv.Label, err)
			}
			taken = append(taken, mv.Label)
		}
		if len(taken) != 2 {
			t.Errorf("seed %d: answers %v, want one coin call and one \"stop\"", seed, taken)
		}
		if a.Life+b.Life != sum || (a.Life-b.Life != 2 && b.Life-a.Life != 2) {
			t.Errorf("seed %d: life %d/%d, want one flip's 1 life moved", seed, a.Life, b.Life)
		}
	}
}
