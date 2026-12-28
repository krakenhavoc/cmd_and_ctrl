package aiseat_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9306 through the production runner, at the shipped three turns: a bot at
// 40 life with no hand and nothing but lands, drawing lands, one hit from
// ten poison or from 21 commander damage. The opponent only passes, so the
// bot can leave the game only by conceding.
func TestHeuristicConcedesToPoisonAndCommanderDamage(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(bot *game.Player, threat *game.Card)
	}{
		{"poison", func(bot *game.Player, threat *game.Card) {
			bot.Poison, threat.Keywords = 9, []string{"infect"}
		}},
		{"commander damage", func(bot *game.Player, threat *game.Card) {
			threat.IsCommander = true
			bot.CommanderDamage = map[uuid.UUID]int{threat.InstanceID: 17}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !concedesByRound8(t, true, tc.setup) {
				t.Error("the bot played on")
			}
			if concedesByRound8(t, false, tc.setup) {
				t.Error("switch off: the bot conceded; the test no longer shows the difference")
			}
		})
	}
}

func concedesByRound8(t *testing.T, on bool, setup func(*game.Player, *game.Card)) bool {
	t.Helper()
	room := newRoom(t, 2, 9306)
	g := room.Game
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	bot, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		bot.Hand.Cards, bot.Command.Cards = nil, nil
		for i := range bot.Library.Cards {
			c := &bot.Library.Cards[i]
			c.Name, c.TypeLine, c.ManaCost, c.OracleID = "Mountain", "Basic Land — Mountain", "", ""
			c.Power, c.Toughness = 0, 0
		}
		threat := game.Card{
			InstanceID: uuid.New(), Name: "Threat", TypeLine: "Creature — Bear", Power: 4, Toughness: 4,
			Owner: opp.ID, Controller: opp.ID, KnownBy: map[uuid.UUID]bool{bot.ID: true, opp.ID: true},
		}
		setup(bot, &threat)
		g.Battlefield.PushTop(threat)
	})
	g.BumpLayerVersionForTest()

	cfg := heuristic.DefaultConfig()
	cfg.ConcedeOtherClocks = on
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	startBot(t, ctx, room, bot.ID, heuristic.NewWithConfig(cfg), aiseat.Config{}, nil, testLogger())
	startBot(t, ctx, room, opp.ID, &scripted{}, aiseat.Config{}, nil, testLogger())
	var out bool
	waitFor(t, "a concession, or round 8", func() bool {
		var round int
		g.ReadSnapshot(func() { out, round = bot.Eliminated, g.Turn.Round })
		return out || round >= 8
	})
	if out {
		g.ReadSnapshot(func() {
			if bot.LossCause != game.LossConcede || bot.Life != 40 {
				t.Errorf("out by %q at %d life, want a concession at 40", bot.LossCause, bot.Life)
			}
		})
	}
	return out
}
