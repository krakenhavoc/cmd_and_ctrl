package aiseat_test

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// planar_die_bot_test.go is #6519 (a follow-up to epic #4870, ADR 0216
// §4): on a Planechase table the bot seat takes CR 901.9's free planar
// die roll on its own turns. With Config.RollSpareManaDie off it never
// pays {1} or more for another one; with it on (#8328) it pays only in
// its own postcombat main phase, with the mana its turn would lose.
//
// The planes are blank (no static, no chaos ability), so a roll changes
// nothing but the count and, on a Planeswalker face, the plane: the test
// is about the decision, not about any plane's text.

type blankPlanes struct{}

func (blankPlanes) PlanarCards(game.PlanarKinds) []game.Card {
	out := make([]game.Card, 40)
	for i := range out {
		c := game.NewCard(fmt.Sprintf("Blank Plane %02d", i), uuid.Nil)
		c.OracleID = uuid.NewSHA1(uuid.NameSpaceOID, []byte(c.Name)).String()
		c.TypeLine = "Plane — Blankworld"
		c.Layout = "planar"
		out[i] = c
	}
	return out
}

func newPlanechaseRoom(t *testing.T, seed uint64) *ws.Room {
	t.Helper()
	prev := game.PlanarCards
	game.PlanarCards = blankPlanes{}
	t.Cleanup(func() { game.PlanarCards = prev })
	g := game.NewGame()
	for i := 0; i < 2; i++ {
		if _, err := g.AddPlayer(fmt.Sprintf("Bot%d", i), battleDeck(uuid.Nil)); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Planechase: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if err := g.Start(rand.New(rand.NewPCG(seed, seed+1))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return ws.NewRoom(g, testLogger(), "")
}

func TestABotTakesItsFreePlanarDieRollAndNeverPays(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	cfg.RollSpareManaDie = false
	paid := planarDieGame(t, cfg)
	if len(paid) > 0 {
		t.Errorf("the bot paid for a planar die roll: %v", paid)
	}
}

// #8328: with RollSpareManaDie on, the free roll is still taken every
// turn, and every paid roll is in the bot's own postcombat main phase.
func TestABotPaysForThePlanarDieOnlyInItsLastMainPhase(t *testing.T) {
	paid := planarDieGame(t, heuristic.DefaultConfig())
	t.Logf("paid rolls: %v", paid)
	for _, r := range paid {
		if !strings.Contains(r, string(game.StepPostcombatMain)) {
			t.Errorf("a paid roll outside the postcombat main phase: %s", r)
		}
	}
}

// planarDieGame plays the blank-plane game with two heuristic seats on cfg,
// checks the free roll, and returns each paid roll as "turn N (step): label".
func planarDieGame(t *testing.T, cfg heuristic.Config) []string {
	t.Helper()
	const seed, turns = 65190, 8
	room := newPlanechaseRoom(t, seed)
	g := room.Game
	res := playGameWith(t, room, seed, []aiseat.Policy{heuristic.NewWithConfig(cfg), heuristic.NewWithConfig(cfg)}, turns, 120*time.Second, true)

	// Per seat: its own turns that reached a main phase, and its rolls by
	// turn. EventStepBegan carries the turn sequence in Amount.
	type turnKey struct {
		actor uuid.UUID
		seq   int
	}
	mainTurns := map[uuid.UUID]int{}
	rolls := map[turnKey]int{}
	var paid []string
	g.ReadSnapshot(func() {
		seq, lastMain := -1, -1
		var step game.Step
		for _, ev := range g.Events {
			switch {
			case ev.Kind == game.EventStepBegan:
				// Actor is the active player, Amount the turn sequence.
				seq, step = ev.Amount, ev.Step
				if (ev.Step == game.StepPrecombatMain || ev.Step == game.StepPostcombatMain) && lastMain != seq {
					lastMain = seq
					mainTurns[ev.Actor]++
				}
			case ev.Kind == game.EventSpecialAction && strings.HasPrefix(ev.Label, "Roll the planar die"):
				if ev.Label != "Roll the planar die {0}" {
					paid = append(paid, fmt.Sprintf("turn %d (%s): %s", seq, step, ev.Label))
					continue
				}
				rolls[turnKey{ev.Actor, seq}]++
			}
		}
	})
	for k, n := range rolls {
		if n != 1 {
			t.Errorf("seat %s took the free roll %d times on turn %d, want exactly one", k.actor, n, k.seq)
		}
	}
	for _, p := range g.Seats {
		taken := 0
		for k := range rolls {
			if k.actor == p.ID {
				taken++
			}
		}
		// A turn can end before the bot has priority in a main phase with
		// an empty stack only when the game does, so each of its turns that
		// reached a main phase is a roll, bar the last if the budget cut it.
		t.Logf("%s: %d free rolls on %d turns with a main phase", p.Name, taken, mainTurns[p.ID])
		if want := mainTurns[p.ID] - 1; taken < want || taken == 0 {
			t.Errorf("%s rolled on %d of its %d turns with a main phase", p.Name, taken, mainTurns[p.ID])
		}
	}
	if got := res.totals().Rejected; got != 0 {
		t.Errorf("%d moves were rejected: %v", got, res.totals().Rejections)
	}
	return paid
}
