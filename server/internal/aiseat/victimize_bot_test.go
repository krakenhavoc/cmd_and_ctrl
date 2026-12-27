package aiseat_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// victimize_bot_test.go — #8543, whole-engine: the real catalog Victimize
// and Dose of Dawnglow, the real enumerator and wire, the real heuristic.
// Milliseconds each, so not behind AISEAT_GAME_TESTS.

const (
	botVictimizeOracle = "240e85d3-e495-4877-8609-4b4056c402f7"
	botRebirthOracle   = "e1e5592c-3605-4069-89d0-b462dec83516"
	botDawnglowOracle  = "f852bc33-e2f8-43be-9e6e-7badd1f894ef"
)

// botCreature is a creature card of p's, known to all.
func botCreature(g *game.Game, p *game.Player, name, cost string, power int, token bool) game.Card {
	typeLine := "Creature — Giant"
	if token {
		typeLine = "Token " + typeLine
	}
	c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost, Colors: []string{"B"},
		Power: power, Toughness: power, Owner: p.ID, Controller: p.ID}
	c.AddKnowersAll(seatIDs(g))
	return c
}

// reanimationTable parks a two-seat game in the bot's first main phase with
// Swamps, a spell in hand, two 6/6s in its graveyard and bf on its
// battlefield. It returns the graveyard cards' ids.
func reanimationTable(t *testing.T, seed uint64, name, oracle, typeLine, cost string, bf func(*game.Game, *game.Player) []game.Card) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g := newSettledTable(t, seed)
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	var yard []uuid.UUID
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			p.Hand.Cards = nil
		}
		for i := 0; i < 5; i++ {
			s := game.Card{InstanceID: uuid.New(), Name: "Swamp", TypeLine: "Basic Land — Swamp", Owner: me.ID, Controller: me.ID}
			s.AddKnowersAll(seatIDs(g))
			g.Battlefield.PushTop(s)
		}
		for _, n := range []string{"First Titan", "Second Titan"} {
			c := botCreature(g, me, n, "{4}{B}{B}", 6, false)
			yard = append(yard, c.InstanceID)
			me.Graveyard.PushTop(c)
		}
		for _, c := range bf(g, me) {
			g.Battlefield.PushTop(c)
		}
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: name, OracleID: oracle, TypeLine: typeLine, ManaCost: cost,
			Colors: []string{"B"}, Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}})
	})
	g.BumpLayerVersionForTest()
	return g, me, yard
}

// playMainPhase is one decision of the bot's and, when that is a cast, the
// stack it leaves. It returns what the bot did.
func playMainPhase(t *testing.T, g *game.Game, me *game.Player, pol aiseat.Policy) []legal.Move {
	t.Helper()
	moves := legal.EnumerateFor(g, me.ID)
	d, err := pol.Decide(context.Background(), aiseat.Input{View: protocol.ViewOfGameFor(g, me.ID.String()), Seat: me.ID, Moves: moves})
	if err != nil {
		t.Fatal(err)
	}
	if d.Index == aiseat.Decline {
		return nil
	}
	mv := moves[d.Index]
	t.Logf("%s — %s", mv.Label, d.Reason)
	if mv.Kind != legal.KindCast {
		return nil
	}
	dispatchMove(t, g, mv)
	return append([]legal.Move{mv}, playOutTheStack(t, g, me, pol)...)
}

func TestHeuristicVictimizesItsTokenForTwoCreatures(t *testing.T) {
	var spare, keeper uuid.UUID
	g, me, yard := reanimationTable(t, 8543, "Victimize", botVictimizeOracle, "Sorcery", "{2}{B}", func(g *game.Game, p *game.Player) []game.Card {
		a, b := botCreature(g, p, "Keeper", "{2}{B}", 4, false), botCreature(g, p, "Goblin", "", 1, true)
		keeper, spare = a.InstanceID, b.InstanceID
		return []game.Card{a, b}
	})
	if made := playMainPhase(t, g, me, heuristic.New()); len(made) == 0 {
		t.Fatal("the bot did not cast Victimize with a token to give up and two 6/6s in its graveyard")
	}
	for _, id := range yard {
		if !ogreOnBattlefield(g, id) {
			t.Errorf("a chosen 6/6 did not return")
		}
	}
	if ogreOnBattlefield(g, spare) || !ogreOnBattlefield(g, keeper) {
		t.Errorf("token still there: %v, 4/4 still there: %v; want the token sacrificed", ogreOnBattlefield(g, spare), ogreOnBattlefield(g, keeper))
	}
}

func TestHeuristicHoldsVictimizeWithNothingToSacrifice(t *testing.T) {
	none := func(*game.Game, *game.Player) []game.Card { return nil }
	g, me, _ := reanimationTable(t, 8543, "Victimize", botVictimizeOracle, "Sorcery", "{2}{B}", none)
	offered := false
	for _, m := range legal.EnumerateFor(g, me.ID) {
		offered = offered || m.Kind == legal.KindCast
	}
	if !offered {
		t.Fatal("Victimize was not offered: the test shows nothing (it is castable with no creature)")
	}
	if made := playMainPhase(t, g, me, heuristic.New()); len(made) != 0 {
		t.Errorf("the bot cast %q with no creature to sacrifice", made[0].Label)
	}
}

func TestHeuristicHoldsVictimizeForACreatureWorthMore(t *testing.T) {
	g, me, _ := reanimationTable(t, 8543, "Victimize", botVictimizeOracle, "Sorcery", "{2}{B}", func(g *game.Game, p *game.Player) []game.Card {
		return []game.Card{botCreature(g, p, "Colossus", "{8}{B}{B}", 30, false)}
	})
	if made := playMainPhase(t, g, me, heuristic.New()); len(made) != 0 {
		t.Errorf("the bot cast %q, whose sacrifice is its only creature, a 30/30", made[0].Label)
	}
}

// Proclamation of Rebirth can be cast for no targets. With only 6/6s in the
// graveyard it returns nothing, and is held; with a one-drop there it isn't.
func TestHeuristicCastsProclamationOnlyForACardItCanReturn(t *testing.T) {
	none := func(*game.Game, *game.Player) []game.Card { return nil }
	for _, withElf := range []bool{false, true} {
		g, me, _ := reanimationTable(t, 8543, "Proclamation of Rebirth", botRebirthOracle, "Sorcery", "{2}{B}", none)
		if withElf {
			g.WithWriteLock(func() { me.Graveyard.PushTop(botCreature(g, me, "Shade", "{B}", 3, false)) })
			g.BumpLayerVersionForTest()
		}
		if cast := len(playMainPhase(t, g, me, heuristic.New())) > 0; cast != withElf {
			t.Errorf("with a one-drop in the graveyard: %v, cast: %v", withElf, cast)
		}
	}
}

// Dose of Dawnglow outside the main phase: the two counters go on a body
// that survives them, not on the 3/2 they kill.
func TestHeuristicBlightsTheCreatureThatSurvivesIt(t *testing.T) {
	var bear uuid.UUID
	g, me, yard := reanimationTable(t, 8543, "Dose of Dawnglow", botDawnglowOracle, "Instant", "{4}{B}", func(g *game.Game, p *game.Player) []game.Card {
		b := botCreature(g, p, "Raider", "{1}{B}", 2, false)
		b.Power = 3
		bear = b.InstanceID
		return []game.Card{b}
	})
	advanceToStep(t, g, game.StepEnd)
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Kind == legal.KindCast {
			dispatchMove(t, g, m)
			break
		}
	}
	made := playOutTheStack(t, g, me, heuristic.New())
	if len(made) == 0 {
		t.Fatal("no blight was asked")
	}
	back := 0
	for _, id := range yard {
		if ogreOnBattlefield(g, id) {
			back++
		}
	}
	if back != 1 || !ogreOnBattlefield(g, bear) {
		t.Errorf("%d returned, the 3/2 alive: %v; want one back and the counters off the 3/2", back, ogreOnBattlefield(g, bear))
	}
}
