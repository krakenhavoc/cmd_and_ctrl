package aiseat_test

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// give_up_boards_test.go holds the helpers of #9463, #9468 and #9470:
// boards where the bot gave up the wrong permanent, on the real engine,
// the real catalog and the real enumerator, with the ordering hooks the
// runner sets (enumerationOrder).

// giveUpTable is a settled table of four with no hands and no commanders.
func giveUpTable(t *testing.T, seed uint64) *game.Game {
	t.Helper()
	g := newRoom(t, 4, seed).Game
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			p.Hand.Cards, p.Command.Cards = nil, nil
		}
	})
	return g
}

// giveUpPut puts c on the battlefield under owner's control, seen by all.
func giveUpPut(g *game.Game, owner *game.Player, c game.Card) uuid.UUID {
	c.InstanceID, c.Owner, c.Controller = uuid.New(), owner.ID, owner.ID
	c.AddKnowersAll(seatIDs(g))
	g.WithWriteLock(func() { g.Battlefield.PushTop(c) })
	g.BumpLayerVersionForTest()
	return c.InstanceID
}

// giveUpWindow is seat's decision input as the runner builds it for pol.
func giveUpWindow(g *game.Game, pol *heuristic.Policy, seat uuid.UUID) aiseat.Input {
	in := aiseat.Input{View: protocol.ViewOfGameFor(g, seat.String()), Seat: seat}
	in.Moves = legal.EnumerateForWithOptions(g, seat, legal.Options{
		OrderTargets:  pol.TargetOrder(in),
		OrderCostFuel: pol.CostFuelPrice(in),
	})
	return in
}

// giveUpDecide is the move pol takes in seat's window.
func giveUpDecide(t *testing.T, g *game.Game, pol *heuristic.Policy, seat uuid.UUID) legal.Move {
	t.Helper()
	in := giveUpWindow(g, pol, seat)
	d, err := pol.Decide(context.Background(), in)
	if err != nil || d.Index < 0 || d.Index >= len(in.Moves) {
		t.Fatalf("decision %+v of %d moves, error %v", d, len(in.Moves), err)
	}
	return in.Moves[d.Index]
}

func giveUpDispatch(t *testing.T, g *game.Game, m legal.Move) {
	t.Helper()
	if err := actions.Dispatch(g, actions.Action{Type: actions.Type(m.Type), Player: m.Player, Caller: m.Player, Params: m.Params}); err != nil {
		t.Fatalf("the engine refused %q: %v", m.Label, err)
	}
}

// giveUpNames is the names of the cards a card-set answer names, sorted.
func giveUpNames(t *testing.T, g *game.Game, m legal.Move) []string {
	t.Helper()
	var p struct {
		CardIDs []uuid.UUID `json:"card_ids"`
	}
	if err := json.Unmarshal(m.Params, &p); err != nil {
		t.Fatal(err)
	}
	var out []string
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if slices.Contains(p.CardIDs, c.InstanceID) {
				out = append(out, c.Name)
			}
		}
	})
	slices.Sort(out)
	return out
}

// giveUpPolicy is today's heuristic with one switch set by f.
func giveUpPolicy(f func(*heuristic.Config)) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	f(&cfg)
	return heuristic.NewWithConfig(cfg)
}
