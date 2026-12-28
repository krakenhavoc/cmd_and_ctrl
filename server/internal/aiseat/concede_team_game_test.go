package aiseat_test

import (
	"context"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// A Two-Headed Giant team at 3 life: the bot has no hand and no creatures,
// its teammate has three. A concession is the whole team's (CR 810.8b), so
// the bot plays on. Everybody else only passes, so the team can leave the
// game only by the bot conceding.
func TestHeuristicNeverConcedesItsTeammatesGame(t *testing.T) {
	if teamConcedesByRound8(t, true) {
		t.Error("the bot conceded, and its teammate lost with a board")
	}
	if !teamConcedesByRound8(t, false) {
		t.Error("switch off: the bot played on; the test no longer shows the difference")
	}
}

func teamConcedesByRound8(t *testing.T, on bool) bool {
	t.Helper()
	room := newTwoHeadedRoom(t, 9306)
	g := room.Game
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	var bot, mate, opp *game.Player
	bot = g.Seats[0]
	for _, p := range g.Seats[1:] {
		if p.Team == bot.Team {
			mate = p
		} else {
			opp = p
		}
	}
	g.WithWriteLock(func() {
		// The engine brings the teammate to the same total.
		bot.Life = 3
		bot.Hand.Cards, bot.Command.Cards = nil, nil
		for i := range bot.Library.Cards {
			c := &bot.Library.Cards[i]
			c.Name, c.TypeLine, c.ManaCost, c.OracleID = "Mountain", "Basic Land — Mountain", "", ""
			c.Power, c.Toughness = 0, 0
		}
	})
	for range 3 {
		limitPush(g, mate, "Ogre", "Creature — Ogre", "", 5, 5)
	}
	limitPush(g, opp, "Bear", "Creature — Bear", "", 2, 2)

	cfg := heuristic.DefaultConfig()
	cfg.ConcedeSparesTeammate = on
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	startBot(t, ctx, room, bot.ID, heuristic.NewWithConfig(cfg), aiseat.Config{}, nil, testLogger())
	for _, p := range g.Seats[1:] {
		startBot(t, ctx, room, p.ID, &scripted{}, aiseat.Config{}, nil, testLogger())
	}
	var out bool
	waitFor(t, "a concession, or round 8", func() bool {
		var round int
		g.ReadSnapshot(func() { out, round = mate.Eliminated, g.Turn.Round })
		return out || round >= 8
	})
	if out {
		g.ReadSnapshot(func() {
			if bot.LossCause != game.LossConcede || bot.Life != 3 || mate.Life != 3 {
				t.Errorf("the team left by %q in round %d, step %s, life %d/%d, want a concession", bot.LossCause, g.Turn.Round, g.Turn.Step, bot.Life, mate.Life)
			}
		})
	}
	return out
}

// newTwoHeadedRoom is newRoom for a Two-Headed Giant table of four.
func newTwoHeadedRoom(t *testing.T, seed uint64) *ws.Room {
	t.Helper()
	g := game.NewGame()
	for range 4 {
		if _, err := g.AddPlayer("Bot", monoRedDeck(uuid.Nil)); err != nil {
			t.Fatal(err)
		}
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatal(err)
	}
	if err := g.Start(rand.New(rand.NewPCG(seed, seed+1))); err != nil {
		t.Fatal(err)
	}
	return ws.NewRoom(g, testLogger(), "")
}
