package aiseat_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// loop_census_test.go — #10139, ADR 0253: the server's cycle detector on
// a census of real loops, with the real catalog and the real engine.
// Every move is a legal move (internal/legal) dispatched through
// actions.Dispatch; the test plays the loop's choices the way a person
// would, and passes otherwise. Each loop must be found after three
// identical iterations and handled as CR 104.4b / 732 say:
//
//   - Sanguine Bond + Exquisite Blood, heads-up: mandatory, and it ends
//     the game, so it runs to the win.
//   - Kiki-Jiki + Zealous Conscripts: optional (each activation is a
//     choice), so ADR 0193's shortcut opens for its controller.
//   - Niv-Mizzet, the Firemind + Curiosity: optional (Curiosity's "you
//     may draw"), the shortcut again.
//   - Sanguine Bond + Exquisite Blood into a Platinum Angel, and
//     Marauding Blight-Priest + Exquisite Blood into a Platinum Angel:
//     mandatory trigger loops with no way to stop, so draws.
//
// Not behind AISEAT_GAME_TESTS: each loop is well under a second.

const (
	censusKikiOracle       = "a34b7416-cfe3-4a1e-a8c1-a3056b747519"
	censusConscriptsOracle = "1dae6f39-2cbd-485c-b190-017a26401fd4"
	censusNivOracle        = "959acb66-84ca-4535-bca2-ad591895735e"
	censusCuriosityOracle  = "223fa044-d387-4884-bf4e-75f1b61c6a46"
	censusBondOracle       = "73089a39-a2f6-4aa2-a058-e6551475153d"
	censusAngelOracle      = "b148578c-c0bf-4785-b97c-4b6f83028008"
)

// censusTable is a fresh game at seats players, past the mulligans, in
// the active player's precombat main phase with every hand empty. The
// active player is returned.
func censusTable(t *testing.T, seats int, seed uint64) (*game.Game, *game.Player) {
	t.Helper()
	g := newRoom(t, seats, seed).Game
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	me := g.Seats[g.Turn.ActiveSeat]
	advanceToStep(t, g, game.StepPrecombatMain)
	for _, p := range g.Seats {
		p.Hand.Cards = nil
	}
	return g, me
}

// censusPicker chooses a move for seat from moves, or returns -1 to
// take the default (the first pass, else the first move).
type censusPicker func(seat uuid.UUID, moves []legal.Move) int

// censusDrive plays the table until done() or the game ends, for at
// most limit moves, and returns the moves made. It fails on a table
// nobody can act at.
func censusDrive(t *testing.T, g *game.Game, limit int, pick censusPicker, done func() bool) int {
	t.Helper()
	for step := 0; step < limit; step++ {
		if g.State != game.StateActive || done() {
			return step
		}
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
			t.Fatalf("move %d: nobody to act in %s", step, g.Turn.Step)
		}
		moves := legal.EnumerateFor(g, seat)
		if len(moves) == 0 {
			t.Fatalf("move %d: %s was offered nothing", step, seat)
		}
		i := -1
		if pick != nil {
			i = pick(seat, moves)
		}
		if i < 0 {
			i = 0
			for j, m := range moves {
				if m.Kind == legal.KindPass {
					i = j
					break
				}
			}
		}
		dispatchMove(t, g, moves[i])
	}
	if g.State == game.StateActive && !done() {
		t.Fatalf("still going after %d moves; cycle %+v", limit, g.CurrentLoopCycle())
	}
	return limit
}

// censusByLabel picks the first of seat's moves whose label holds every
// one of parts.
func censusByLabel(moves []legal.Move, parts ...string) int {
	for i, m := range moves {
		ok := true
		for _, p := range parts {
			if !strings.Contains(m.Label, p) {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}

func censusEnter(g *game.Game, owner *game.Player, name, oracle, typeLine string, pt int) uuid.UUID {
	return enterForTest(g, game.Card{Name: name, OracleID: oracle, TypeLine: typeLine,
		Power: pt, Toughness: pt, Owner: owner.ID, Controller: owner.ID})
}

// censusDrainLoop seeds Exquisite Blood and payoff under me and starts
// the loop with one life gained.
func censusDrainLoop(t *testing.T, g *game.Game, me *game.Player, payoff, payoffOracle, payoffType string) {
	t.Helper()
	censusEnter(g, me, payoff, payoffOracle, payoffType, 3)
	censusEnter(g, me, "Exquisite Blood", botExquisiteBloodOracle, "Enchantment", 0)
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 1) })
}

// TestCensusSanguineBondAndExquisiteBloodRunsToTheWin: heads-up, the
// pair is mandatory and drains the one opponent to 0. The detector
// calls it a running loop, never a draw, and the controller wins.
func TestCensusSanguineBondAndExquisiteBloodRunsToTheWin(t *testing.T) {
	g, me := censusTable(t, 2, 1013901)
	censusDrainLoop(t, g, me, "Sanguine Bond", censusBondOracle, "Enchantment")
	var seen *game.LoopCycle
	censusDrive(t, g, 5000, nil, func() bool {
		if c := g.CurrentLoopCycle(); c != nil && seen == nil {
			seen = c
		}
		return false
	})
	if seen == nil || seen.Kind != game.LoopCycleMandatory || seen.Outcome != game.LoopCycleRuns {
		t.Fatalf("cycle %+v, want a mandatory loop that runs", seen)
	}
	if o := g.Result(); o == nil || o.Kind != game.OutcomeWin || o.Winner != me.ID {
		t.Fatalf("outcome %+v, want %s to win", o, me.Name)
	}
}

// censusLoopDraw is a mandatory drain into a Platinum Angel: the drained
// player can't lose, so the loop has no way to stop (CR 104.4b).
func censusLoopDraw(t *testing.T, payoff, payoffOracle, payoffType string) {
	t.Helper()
	g, me := censusTable(t, 2, 1013904)
	for _, p := range g.Seats {
		if p.ID != me.ID {
			censusEnter(g, p, "Platinum Angel", censusAngelOracle, "Artifact Creature — Angel", 4)
		}
	}
	censusDrainLoop(t, g, me, payoff, payoffOracle, payoffType)
	var seen *game.LoopCycle
	moves := censusDrive(t, g, 5000, nil, func() bool {
		if c := g.CurrentLoopCycle(); c != nil && seen == nil {
			seen = c
		}
		return false
	})
	if seen == nil || seen.Kind != game.LoopCycleMandatory || seen.Outcome != game.LoopCycleDraw {
		t.Fatalf("cycle %+v, want a mandatory loop announced as a draw", seen)
	}
	o := g.Result()
	if o == nil || o.Kind != game.OutcomeDraw || o.Cause != game.OutcomeCauseMandatoryLoop {
		t.Fatalf("outcome %+v after %d moves, want CR 104.4b's draw", o, moves)
	}
}

func TestCensusSanguineBondIntoAPlatinumAngelIsADraw(t *testing.T) {
	censusLoopDraw(t, "Sanguine Bond", censusBondOracle, "Enchantment")
}

func TestCensusBlightPriestIntoAPlatinumAngelIsADraw(t *testing.T) {
	censusLoopDraw(t, "Marauding Blight-Priest", botBlightPriestOracle, "Creature — Vampire Cleric")
}

// TestCensusKikiJikiAndZealousConscriptsOpensTheShortcut: the player
// activates Kiki-Jiki on Zealous Conscripts, and the token's trigger
// untaps Kiki-Jiki. Optional: after three identical iterations the
// shortcut recording opens for the player, and nothing is a draw.
func TestCensusKikiJikiAndZealousConscriptsOpensTheShortcut(t *testing.T) {
	g, me := censusTable(t, 4, 1013902)
	kiki := censusEnter(g, me, "Kiki-Jiki, Mirror Breaker", censusKikiOracle, "Legendary Creature — Goblin Shaman", 2)
	censusEnter(g, me, "Zealous Conscripts", censusConscriptsOracle, "Creature — Giant Warrior", 3)
	activations := 0
	pick := func(seat uuid.UUID, moves []legal.Move) int {
		if seat != me.ID {
			return -1
		}
		if i := censusByLabel(moves, "Kiki-Jiki, Mirror Breaker: {T}"); i >= 0 && censusStackEmpty(g) {
			activations++
			return i
		}
		// The token's trigger: gain control of Kiki-Jiki and untap it.
		for i, m := range moves {
			if strings.Contains(string(m.Params), kiki.String()) && m.Kind != legal.KindPass {
				return i
			}
		}
		return -1
	}
	censusDrive(t, g, 3000, pick, func() bool { return g.CurrentLoopCycle() != nil })
	c := g.CurrentLoopCycle()
	if c == nil || c.Kind != game.LoopCycleOptional || c.Outcome != game.LoopCycleProposal || c.Controller != me.ID {
		t.Fatalf("cycle %+v after %d activations, want an optional loop proposed for %s", c, activations, me.Name)
	}
	if activations > 4 {
		t.Errorf("found after %d activations, want 3", activations)
	}
	if r := g.CurrentLoopRecording(); r == nil || !r.Auto || r.Recorder != me.ID {
		t.Fatalf("recording %+v, want the automatic one for %s", r, me.Name)
	}
}

// TestCensusNivMizzetAndCuriosityOpensTheShortcut: Niv-Mizzet wearing
// Curiosity pings an opponent for each card drawn, and Curiosity may
// draw a card for each ping. Optional ("you may"), so the shortcut.
func TestCensusNivMizzetAndCuriosityOpensTheShortcut(t *testing.T) {
	g, me := censusTable(t, 4, 1013903)
	niv := censusEnter(g, me, "Niv-Mizzet, the Firemind", censusNivOracle, "Legendary Creature — Dragon Wizard", 4)
	aura := uuid.New()
	c := game.Card{InstanceID: aura, Name: "Curiosity", OracleID: censusCuriosityOracle, TypeLine: "Enchantment — Aura",
		Owner: me.ID, Controller: me.ID, AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: niv}}
	enterForTest(g, c)
	victim := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	victim.Life = 400
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) })
	pick := func(seat uuid.UUID, moves []legal.Move) int {
		if seat != me.ID {
			return -1
		}
		for i, m := range moves {
			if m.Kind != legal.KindPass && strings.Contains(string(m.Params), victim.ID.String()) {
				return i
			}
		}
		if i := censusByLabel(moves, "Yes"); i >= 0 {
			return i
		}
		if i := censusByLabel(moves, "yes"); i >= 0 {
			return i
		}
		return -1
	}
	censusDrive(t, g, 3000, pick, func() bool { return g.CurrentLoopCycle() != nil })
	cyc := g.CurrentLoopCycle()
	if cyc == nil || cyc.Kind != game.LoopCycleOptional || cyc.Outcome != game.LoopCycleProposal || cyc.Controller != me.ID {
		t.Fatalf("cycle %+v, want an optional loop proposed for %s (victim at %d)", cyc, me.Name, victim.Life)
	}
	if victim.Life < 400-4 {
		t.Errorf("found after %d pings, want 3", 400-victim.Life)
	}
}

func censusStackEmpty(g *game.Game) bool {
	empty := true
	g.ReadSnapshot(func() { empty = len(g.StackMeta) == 0 && len(g.PendingTriggers) == 0 })
	return empty
}
