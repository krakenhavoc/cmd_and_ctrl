package suite

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"encoding/json"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestThievingSkydiverPosition8259WithItsXOffers: judged-6bcbd4d5-803-s1 as
// a live window is offered now, the steal stamped (issue7654_test.go) and
// the Skydiver on offer at each X the bot names. At X=2 it takes a Thought
// Vessel and leaves two mana for Ghostly Pilferer; the judged play, X=4 for
// Thran Dynamo, is still worth more. With the Dynamo gone the bot takes the
// Vessel's X and casts both.
func TestThievingSkydiverPosition8259WithItsXOffers(t *testing.T) {
	window := func(dynamo bool) Position {
		pos := issue7652Position(t, "judged-6bcbd4d5-803-s1")
		stamp7654(t, pos, "Thieving Skydiver", func(c *protocol.CardView) {
			c.Purpose = &protocol.PurposeView{Kicked: &protocol.PurposeView{EntersSteals: "artifact", EntersStealsUpToX: true}}
		})
		if !dynamo {
			bf := &pos.Input.View.Battlefield
			bf.Cards = slices.DeleteFunc(slices.Clone(bf.Cards), func(c protocol.CardView) bool { return c.Name == "Thran Dynamo" })
		}
		k := slices.IndexFunc(pos.Input.Moves, func(m legal.Move) bool { return m.Value != nil })
		if k < 0 || !strings.Contains(pos.Input.Moves[k].Label, "for X=4") {
			t.Fatal("the position no longer offers the Skydiver kicked for X=4")
		}
		kick := pos.Input.Moves[k]
		moves := slices.Clone(pos.Input.Moves)
		for _, x := range heuristic.New().XOffer(pos.Input)(uuid.UUID(kick.Source), *kick.Value.Min, *kick.Value.Max) {
			if x == 4 {
				continue
			}
			var params map[string]any
			if err := json.Unmarshal(kick.Params, &params); err != nil {
				t.Fatal(err)
			}
			params["x_value"] = x
			m, cost := kick, *kick.Cost
			raw, err := json.Marshal(params)
			if err != nil {
				t.Fatal(err)
			}
			cost.Mana = fmt.Sprintf("{%d}{U}", x+1)
			m.Params, m.Cost, m.Label = raw, &cost, strings.Replace(kick.Label, "X=4", fmt.Sprintf("X=%d", x), 1)
			moves = append(moves, m)
		}
		pos.Input.Moves = moves
		return pos
	}
	chosen := func(pos Position) (string, int) {
		d, tr, err := heuristic.New().DecideTraced(context.Background(), pos.Input)
		if err != nil {
			t.Fatal(err)
		}
		return pos.Input.Moves[d.Index].Label, len(tr.Plan)
	}
	with := window(true)
	if n := len(with.Input.Moves) - len(issue7652Position(t, with.ID).Input.Moves); n != 1 {
		t.Errorf("%d smaller X values on offer, want one (X=2)", n)
	}
	if got, _ := chosen(with); got != "Cast Thieving Skydiver for X=4 (Kicker {X})" {
		t.Errorf("chose %q, want the Dynamo at X=4", got)
	}
	if got, plan := chosen(window(false)); got != "Cast Thieving Skydiver for X=2 (Kicker {X})" || plan != 2 {
		t.Errorf("without the Dynamo chose %q in a plan of %d, want X=2 and a second cast", got, plan)
	}
}
