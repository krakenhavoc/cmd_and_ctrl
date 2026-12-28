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

// winning_loop_game_test.go — Config.WinningLoopsRunOn (#9289, bot257), whole
// engine with the real catalog.
//
// data70's loop (seed 7007407, #7874): Marauding Raptor makes Oathsworn
// Vampire cost {B} and kills it as it enters, Pitiless Plunderer makes the
// Treasure that pays for the next cast from the graveyard, and Skeleton
// Crew makes a Skeleton Pirate each time the Vampire leaves the graveyard,
// which is what the cast is worth to the bot. With Zulaport
// Cutthroat beside them every death drains each opponent by 1 and gains
// the bot the life that keeps the Vampire castable, so the loop is a win:
// three opponents at 30 need 30 times round. StopCastLoops alone stops it
// at 25 with every opponent alive.

const (
	botRaptorOracle    = "b3fe2f61-c58e-4ebc-a5e3-99d6b6f62caf"
	botVampireOracle   = "e1fb696f-1df8-4571-9710-0d79001326d3"
	botPlundererOracle = "a784481f-eccb-4112-bb38-04a659319660"
	botZulaportOracle  = "76b003e0-15af-4f22-bdf2-1ade5430964a"
	botSkeletonOracle  = "2536750c-3c4f-4e00-b517-680ad4fd2ecc"
)

// playVampireDrain sets the loop up for the active seat and plays the
// turn out with pol in that seat and today's heuristic in the others. It
// returns the game, the bot and how many casts the bot made.
func playVampireDrain(t *testing.T, pol *heuristic.Policy, oppLife int) (*game.Game, *game.Player, int) {
	t.Helper()
	g := newRoom(t, 4, 7007407).Game
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	me := g.Seats[g.Turn.ActiveSeat]
	advanceToStep(t, g, game.StepPrecombatMain)
	for _, p := range g.Seats {
		p.Hand.Cards = nil
		if p.ID != me.ID {
			p.Life = oppLife
		}
	}
	enterForTest(g, game.Card{Name: "Marauding Raptor", OracleID: botRaptorOracle, ManaCost: "{1}{R}",
		TypeLine: "Creature — Dinosaur", Power: 2, Toughness: 3, Owner: me.ID, Controller: me.ID})
	enterForTest(g, game.Card{Name: "Pitiless Plunderer", OracleID: botPlundererOracle, ManaCost: "{3}{B}",
		TypeLine: "Creature — Human Pirate", Power: 1, Toughness: 4, Owner: me.ID, Controller: me.ID})
	enterForTest(g, game.Card{Name: "Zulaport Cutthroat", OracleID: botZulaportOracle, ManaCost: "{1}{B}",
		TypeLine: "Creature — Human Rogue Ally", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	enterForTest(g, game.Card{Name: "Skeleton Crew", OracleID: botSkeletonOracle, ManaCost: "{3}{B}",
		TypeLine: "Creature — Skeleton Pirate", Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	seedBattlefield(g, me, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
	seedGraveyard(g, me, game.Card{Name: "Oathsworn Vampire", OracleID: botVampireOracle, ManaCost: "{1}{B}",
		TypeLine: "Creature — Vampire Knight", Power: 2, Toughness: 2})
	// The Vampire can be cast from the graveyard in a turn its owner
	// gained life.
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 1) })

	turn := g.Turn.Seq
	others := heuristic.New()
	casts := 0
	for step := 0; step < 20000 && g.State == game.StateActive && g.Turn.Seq == turn; step++ {
		var seat uuid.UUID
		g.ReadSnapshot(func() {
			for _, c := range g.PendingChoices {
				if c != nil {
					seat = c.Chooser
					return
				}
			}
			if h := g.Turn.PriorityHolder; h >= 0 && h < len(g.Seats) {
				seat = g.Seats[h].ID
			}
		})
		if seat == uuid.Nil {
			t.Fatalf("step %d: nobody to act in %s", step, g.Turn.Step)
		}
		moves := legal.EnumerateFor(g, seat)
		if len(moves) == 0 {
			t.Fatalf("step %d: %s was offered nothing", step, seat)
		}
		// One policy per seat, as the tiers build them: the loop caps
		// are policy memory of the bot's own turn.
		seatPol := others
		if seat == me.ID {
			seatPol = pol
		}
		d, err := seatPol.Decide(context.Background(), aiseat.Input{
			View: protocol.ViewOfGameFor(g, seat.String()), Seat: seat, Moves: moves,
		})
		if err != nil || d.Index < 0 || d.Index >= len(moves) {
			t.Fatalf("step %d: policy: index %d, %v", step, d.Index, err)
		}
		mv := moves[d.Index]
		if mv.Kind == legal.KindCast && seat == me.ID {
			casts++
		}
		dispatchMove(t, g, mv)
	}
	return g, me, casts
}

func TestADrainLoopOfCastsRunsToTheWin(t *testing.T) {
	g, me, casts := playVampireDrain(t, heuristic.New(), 30)
	if g.State == game.StateActive {
		for _, p := range g.Seats {
			if p.ID != me.ID {
				t.Logf("%s at %d life", p.Name, p.Life)
			}
		}
		t.Fatalf("the drain loop stopped after %d casts with the game still on", casts)
	}
	if me.Eliminated {
		t.Fatal("the loop's controller lost")
	}
	for _, p := range g.Seats {
		if p.ID != me.ID && !p.Eliminated {
			t.Errorf("%s is still in the game at %d life", p.Name, p.Life)
		}
	}
}

func TestADrainLoopOfCastsStopsAtTheCapWithTheSwitchOff(t *testing.T) {
	off := heuristic.NewWithConfig(func() heuristic.Config {
		c := heuristic.DefaultConfig()
		c.WinningLoopsRunOn = false
		return c
	}())
	g, me, casts := playVampireDrain(t, off, 30)
	if g.State != game.StateActive || me.Eliminated {
		t.Fatalf("with WinningLoopsRunOn off the game ended (state %s): the test shows nothing", g.State)
	}
	if casts > 26 {
		t.Errorf("with WinningLoopsRunOn off the bot cast %d times, want the cap", casts)
	}
}
