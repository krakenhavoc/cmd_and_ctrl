package aiseat_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// commander_return_owed_bot_test.go is #7784 through the real engine and
// catalog cards: a commander exiled by Otherworldly Journey, or destroyed
// under Supernatural Stamina, is owed a return to the battlefield, so the
// bot answers CR 903.9a's question no and the commander comes back.

const (
	otherworldlyJourneyOracle = "4a080242-412d-4968-ad57-2667dab977f5"
	supernaturalStaminaOracle = "65756e6d-9825-4ed6-91c4-79f1e3bd4ae5"
)

// owedReturnTable is a settled two-seat table in seat 0's main phase with
// a commander of seat 0's on the battlefield.
func owedReturnTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := newSettledTable(t, 7784)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	c := game.Card{
		InstanceID: uuid.New(), Name: "Test Commander", TypeLine: "Legendary Creature — Bear",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID, IsCommander: true,
	}
	c.AddKnowersAll(seatIDs(g))
	g.Battlefield.PushTop(c)
	return g, me, c.InstanceID
}

// answerCommanderReturnAsTheBot asks today's heuristic, or one with cfg,
// the open commander_return prompt and dispatches its answer.
func answerCommanderReturnAsTheBot(t *testing.T, g *game.Game, seat uuid.UUID, cfg heuristic.Config) string {
	t.Helper()
	if effectstest.CommanderReturnPromptFor(g, seat) == nil {
		t.Fatal("no commander_return prompt")
	}
	moves := legal.EnumerateFor(g, seat)
	d, err := heuristic.NewWithConfig(cfg).Decide(context.Background(), aiseat.Input{
		View: protocol.ViewOfGameFor(g, seat.String()), Seat: seat, Moves: moves,
	})
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	m := moves[d.Index]
	if err := actions.Dispatch(g, actions.Action{Type: actions.Type(m.Type), Player: m.Player, Caller: seat, Params: m.Params}); err != nil {
		t.Fatalf("dispatch %q: %v", m.Label, err)
	}
	return m.Label
}

func commanderOnBattlefield(g *game.Game, owner uuid.UUID) bool {
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Test Commander" && c.Owner == owner {
			return true
		}
	}
	return false
}

func TestBotWaitsForOtherworldlyJourneysReturnOfItsCommander(t *testing.T) {
	for _, on := range []bool{true, false} {
		g, me, cmdr := owedReturnTable(t)
		effectstest.CastCatalogSpell(t, g, "Otherworldly Journey", "Instant — Arcane", otherworldlyJourneyOracle,
			[]game.TargetRef{{Kind: game.TargetCard, ID: cmdr}})
		effectstest.PassPriorityAroundTable(t, g)
		cfg := heuristic.DefaultConfig()
		cfg.CommanderAwaitsReturn = on
		label := answerCommanderReturnAsTheBot(t, g, me.ID, cfg)
		effectstest.AdvanceToEndStepOf(t, g, 0)
		effectstest.PassPriorityAroundTable(t, g)
		if back := commanderOnBattlefield(g, me.ID); back != on {
			t.Errorf("switch %v: answered %q, commander back at the end step %v, want %v", on, label, back, on)
		}
	}
}

func TestBotWaitsForSupernaturalStaminasReturnOfItsCommander(t *testing.T) {
	for _, on := range []bool{true, false} {
		g, me, cmdr := owedReturnTable(t)
		effectstest.CastCatalogSpell(t, g, "Supernatural Stamina", "Instant", supernaturalStaminaOracle,
			[]game.TargetRef{{Kind: game.TargetCard, ID: cmdr}})
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.Destroy(t, g, cmdr)
		cfg := heuristic.DefaultConfig()
		cfg.CommanderAwaitsReturn = on
		label := answerCommanderReturnAsTheBot(t, g, me.ID, cfg)
		effectstest.PassPriorityAroundTable(t, g)
		if back := commanderOnBattlefield(g, me.ID); back != on {
			t.Errorf("switch %v: answered %q, commander returned %v, want %v", on, label, back, on)
		}
	}
}
