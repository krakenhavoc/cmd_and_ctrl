package aiseat_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fetch_for_draw_bot_test.go — #7150 through the real cards: at the end
// step before its turn, with three lands up, the bot cracks Flooded Strand
// and casts Fact or Fiction with the land it found.
func TestHeuristicSeatFetchesForFactOrFiction(t *testing.T) {
	on := heuristic.DefaultConfig()
	got := fetchForDrawEndStep(t, on)
	if len(got) != 2 || !strings.HasPrefix(got[0], "Flooded Strand") || got[1] != "Cast Fact or Fiction" {
		t.Errorf("the bot made %v, want the Strand and then Fact or Fiction", got)
	}
	off := on
	// #8239's FetchCountsItsLand cracks the Strand for its own land here,
	// and Fact or Fiction follows; off, the board is the draw's alone.
	off.FetchForEndStepDraw, off.FetchCountsItsLand = false, false
	if got := fetchForDrawEndStep(t, off); slices.Contains(got, "Cast Fact or Fiction") {
		t.Errorf("with FetchForEndStepDraw off the bot made %v; this board no longer shows the problem", got)
	}
}

// fetchForDrawEndStep plays the end step of the seat before the bot's and
// returns the casts and activations the bot made in it.
func fetchForDrawEndStep(t *testing.T, cfg heuristic.Config) []string {
	t.Helper()
	g := newSettledTable(t, 7150)
	advanceToStep(t, g, game.StepEnd)
	active := g.Turn.ActiveSeat
	me, them := g.Seats[1-active], g.Seats[active]
	card := func(owner *game.Player, name, typeLine, cost, oracle string) game.Card {
		return game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle,
			Owner: owner.ID, Controller: owner.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}}
	}
	g.WithWriteLock(func() {
		g.Battlefield.Cards = nil
		for _, s := range g.Seats {
			s.Hand.Cards = nil
			s.Command.Cards = nil
		}
		me.Life = 12
		attacker := card(them, "Big Dumb Beast", "Creature — Beast", "{9}{G}", "")
		attacker.Power, attacker.Toughness = 9, 9
		g.Battlefield.PushTop(attacker)
		for range 3 {
			g.Battlefield.PushTop(card(me, "Swamp", "Basic Land — Swamp", "", ""))
		}
		g.Battlefield.PushTop(card(me, "Flooded Strand", "Land", "", "f3c7af78-a77d-4134-82a2-a5ce84285a84"))
		me.Hand.PushTop(card(me, "Fact or Fiction", "Instant", "{3}{U}", "437b2dab-15e0-4b9a-a204-58622d37a3b3"))
		for _, name := range []string{"Plains", "Island"} {
			me.Library.PushTop(card(me, name, "Basic Land — "+name, "", ""))
		}
	})
	g.BumpLayerVersionForTest()

	pol := heuristic.NewWithConfig(cfg)
	var made []string
	for step := 0; step < 100 && g.Turn.Step == game.StepEnd && g.Turn.ActiveSeat == active; step++ {
		if owesChoice(g, me.ID) {
			driveChoices(t, g, pol, me.ID, 4)
			continue
		}
		if owesChoice(g, them.ID) {
			driveChoices(t, g, pol, them.ID, 4)
			continue
		}
		if g.Turn.PriorityHolder < 0 || g.Seats[g.Turn.PriorityHolder].ID != me.ID {
			if err := g.PassPriority(); err != nil {
				t.Fatalf("PassPriority: %v", err)
			}
			continue
		}
		in := aiseat.Input{View: protocol.ViewOfGameFor(g, me.ID.String()), Seat: me.ID}
		in.Moves = legal.EnumerateForWithOptions(g, me.ID, legal.Options{KeepManaSources: pol.ManaKeep(in)})
		d, err := pol.Decide(context.Background(), in)
		if err != nil {
			t.Fatalf("policy: %v", err)
		}
		if d.Index == aiseat.Decline {
			d.Index = aiseat.PassIndex(in.Moves)
		}
		mv := in.Moves[d.Index]
		if err := actions.Dispatch(g, actions.Action{Type: actions.Type(mv.Type), Player: mv.Player, Caller: me.ID, Params: mv.Params}); err != nil {
			t.Fatalf("the engine refused %q: %v", mv.Label, err)
		}
		if mv.Kind == legal.KindCast || mv.Kind == legal.KindActivate {
			made = append(made, mv.Label)
		}
	}
	return made
}
