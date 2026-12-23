package aiseat_test

import (
	"context"
	"slices"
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

// frantic_search_plan_bot_test.go — #6767 through the real cards, the real
// enumerator and the real auto-tapper: with two Islands, a Swamp and a
// rock the bot casts Frantic Search, untaps the three lands that paid for
// it and casts Talrand. The plan is only right if the payment leaves the
// rock untapped. The auto-tapper alone pays {2} with Sol Ring, and then
// one land untaps and Talrand is a mana short.
func TestHeuristicSeatCastsFranticSearchThenTalrand(t *testing.T) {
	for name, oracle := range map[string]string{
		"Talisman of Dominance": "4c0a0448-b9d6-43a0-8549-64066dac63f0",
		"Sol Ring":              "6ad8011d-3471-4369-9d68-b264cc027487",
	} {
		t.Run(name, func(t *testing.T) {
			on := heuristic.DefaultConfig()
			if got := franticSearchTurn(t, on, name, oracle); !slices.Equal(got, []string{"Cast Frantic Search", "Cast Talrand, Sky Summoner"}) {
				t.Errorf("the bot cast %v, want Frantic Search and then Talrand", got)
			}
			off := on
			off.PlanLandRefunds = false
			if got := franticSearchTurn(t, off, name, oracle); len(got) > 1 {
				t.Errorf("with PlanLandRefunds off the bot cast %v; this board no longer shows the problem", got)
			}
		})
	}
}

// franticSearchTurn plays the bot's first main phase and returns the casts
// it made.
func franticSearchTurn(t *testing.T, cfg heuristic.Config, rock, oracle string) []string {
	t.Helper()
	g := newSettledTable(t, 6767)
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	card := func(name, typeLine, cost, oracle string) game.Card {
		return game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle,
			Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}}
	}
	talrand := card("Talrand, Sky Summoner", "Legendary Creature — Merfolk Wizard", "{2}{U}{U}", "ea1eb902-a23c-44ff-9169-19baf71de238")
	talrand.Power, talrand.Toughness, talrand.Colors = 2, 2, []string{"U"}
	g.WithWriteLock(func() {
		g.Battlefield.Cards = nil
		for _, s := range g.Seats {
			s.Hand.Cards = nil
			s.Command.Cards = nil
		}
		g.Battlefield.PushTop(card(rock, "Artifact", "{1}", oracle))
		for _, name := range []string{"Island", "Island", "Swamp"} {
			g.Battlefield.PushTop(card(name, "Basic Land — "+name, "", ""))
		}
		me.Hand.PushTop(card("Frantic Search", "Instant", "{2}{U}", "16e015b2-f8a3-4b1a-80be-58a8f5fb5e8c"))
		me.Hand.PushTop(talrand)
		// The two cards drawn are the two worth discarding.
		for range 2 {
			me.Library.PushTop(card("Big Dumb Beast", "Creature — Beast", "{9}{G}{G}{G}", ""))
		}
	})
	g.BumpLayerVersionForTest()

	pol := heuristic.NewWithConfig(cfg)
	var casts []string
	for step := 0; step < 200 && g.Turn.Step == game.StepPrecombatMain; step++ {
		if owesChoice(g, me.ID) {
			driveChoices(t, g, pol, me.ID, 4)
			continue
		}
		if g.Turn.PriorityHolder >= 0 && g.Seats[g.Turn.PriorityHolder].ID != me.ID {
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
		if mv.Kind == legal.KindCast {
			casts = append(casts, mv.Label)
		}
	}
	return casts
}
