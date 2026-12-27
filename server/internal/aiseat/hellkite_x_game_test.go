package aiseat_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// hellkite_x_game_test.go is #8951 through the production runner: Gluttonous
// Hellkite's cast trigger reaches the bot declared, the X it names reaches
// the enumerator, and the engine casts at the one it picks.

const oracleGluttonousHellkiteBot = "3093796d-c429-4c79-a33a-31226e00b12c"

// hellkiteTurn plays the bot's precombat main phase with seven lands and
// the Hellkite in hand, against an opponent. It returns the +1/+1 counters
// the Hellkite entered with, whether it entered, and which of `mine` and
// `theirs` were sacrificed.
func hellkiteTurn(t *testing.T, on bool, mine, theirs []game.Card) (counters int, entered bool, gone map[string]bool) {
	t.Helper()
	room := newRoom(t, 2, 8951)
	g := room.Game
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	advanceToStep(t, g, game.StepPrecombatMain)
	bot := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	fodder := map[uuid.UUID]string{}
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			p.Hand.Cards, p.Command.Cards = nil, nil
		}
		for _, l := range []string{"Swamp", "Mountain", "Forest", "Swamp", "Mountain", "Forest", "Swamp"} {
			seedBattlefield(g, bot, game.Card{Name: l, TypeLine: "Basic Land — " + l})
		}
		for _, c := range mine {
			fodder[seedBattlefield(g, bot, c)] = c.Name
		}
		for _, c := range theirs {
			fodder[seedBattlefield(g, opp, c)] = c.Name
		}
		seedHand(g, bot, game.Card{Name: "Gluttonous Hellkite", TypeLine: "Creature — Dragon", ManaCost: "{X}{X}{B}{R}{G}",
			OracleID: oracleGluttonousHellkiteBot, Power: 3, Toughness: 3})
	})
	g.BumpLayerVersionForTest()

	cfg := heuristic.DefaultConfig()
	cfg.PriceCastEdictX = on
	ctx := context.Background()
	me := aiseat.NewStepped(room, bot.ID, heuristic.NewWithConfig(cfg), aiseat.Config{MaxActionsPerWake: 1}, testLogger())
	them := aiseat.NewStepped(room, opp.ID, heuristic.New(), aiseat.Config{MaxActionsPerWake: 1}, testLogger())
	for i := 0; i < 80 && g.Turn.Step == game.StepPrecombatMain; i++ {
		me.Step(ctx)
		if g.Turn.Step == game.StepPrecombatMain {
			them.Step(ctx)
		}
	}
	if n := me.Stats().Rejected; n != 0 {
		t.Errorf("the engine refused %d of the bot's moves", n)
	}
	gone = map[string]bool{}
	for _, n := range fodder {
		gone[n] = true
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		delete(gone, fodder[c.InstanceID])
		if c.Name == "Gluttonous Hellkite" {
			entered, counters = true, c.Counters[game.CounterPlusOne]
		}
	}
	return counters, entered, gone
}

func TestTheHellkiteIsCastForTheOpponentsCreatures(t *testing.T) {
	counters, entered, gone := hellkiteTurn(t, true, nil, []game.Card{stealBear("Ogre", "{3}{R}", 4), stealBear("Giant", "{4}{R}", 5)})
	if !entered || counters != 4 || len(gone) != 2 {
		t.Errorf("entered %v with %d counters, sacrificed %v; want the Ogre, the Giant and 4 counters", entered, counters, gone)
	}
}

func TestTheHellkiteKeepsTheBotsOwnCreatures(t *testing.T) {
	mine := []game.Card{stealBear("Own Giant", "{5}{G}", 8), stealBear("Own Wurm", "{5}{G}", 7)}
	if _, entered, gone := hellkiteTurn(t, true, mine, nil); !entered || len(gone) != 0 {
		t.Errorf("entered %v, sacrificed %v; want it cast for X=0", entered, gone)
	}
	if _, _, gone := hellkiteTurn(t, false, mine, nil); len(gone) == 0 {
		t.Error("with PriceCastEdictX off it sacrificed nothing: the test shows no difference")
	}
}
