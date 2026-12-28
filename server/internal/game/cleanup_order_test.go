package game

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

// cleanup_order_test.go — the order of the cleanup step's two turn-based
// actions. CR 514.1: "First, if the active player's hand contains more
// cards than their maximum hand size … they discard". CR 514.2: "Second,
// the following actions happen simultaneously: all damage marked on
// permanents … is removed and all 'until end of turn' and 'this turn'
// effects end." So while the discard is owed, damage is still marked and
// every such effect still applies.

// pumpUntilEndOfTurn gives one permanent +n/+n until end of turn.
func pumpUntilEndOfTurn(g *Game, id uuid.UUID, n int) {
	g.WithWriteLock(func() {
		g.RegisterScopedEffectForEffect(uuid.New(), g.PinnedObjectsLocked(id),
			[]Mod{ModifyPTMod(n, n)}, g.UntilEndOfTurnDuration(), "test — until end of turn")
		g.RecomputeLayersIfStaleLocked()
	})
}

// wantCreature checks a creature's toughness and marked damage.
func wantCreature(t *testing.T, g *Game, id uuid.UUID, when string, toughness, damage int) {
	t.Helper()
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	c := findCard(g, id)
	if c == nil {
		t.Fatalf("%s: the creature is not on the battlefield", when)
	}
	if got := c.CurrentToughness(); got != toughness || c.DamageMarked != damage {
		t.Errorf("%s: toughness %d with %d damage, want %d with %d", when, got, c.DamageMarked, toughness, damage)
	}
}

// oweOneDiscard walks the active player into cleanup one card over.
func oweOneDiscard(t *testing.T, g *Game) *Player {
	t.Helper()
	active := g.Seats[g.Turn.ActiveSeat]
	advanceTo(t, g, StepEnd)
	fillHandTo(t, g, active, 8)
	advanceIntoCleanup(t, g)
	if g.Turn.Step != StepCleanup || g.DiscardPending[active.ID] != 1 {
		t.Fatalf("expected a one-card cleanup discard, at %s pending=%v", g.Turn.Step, g.DiscardPending)
	}
	return active
}

func answerCleanupDiscard(t *testing.T, g *Game, p *Player) {
	t.Helper()
	if err := g.DiscardSelection(p.ID, []uuid.UUID{p.Hand.Cards[0].InstanceID}); err != nil {
		t.Fatalf("DiscardSelection: %v", err)
	}
}

func TestDamageAndUntilEndOfTurnEffectsLastThroughTheHandSizeDiscard(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	bear := pushCombatant(t, g, g.Seats[0], "Bear", 2, 2)
	pumpUntilEndOfTurn(g, bear, 3)
	if err := g.MarkDamage(bear, 4); err != nil {
		t.Fatal(err)
	}
	p := oweOneDiscard(t, g)
	wantCreature(t, g, bear, "while the discard is owed (CR 514.1)", 5, 4)

	answerCleanupDiscard(t, g, p)
	if g.Turn.ActiveSeat != 1 {
		t.Errorf("the turn did not end: seat %d, %s", g.Turn.ActiveSeat, g.Turn.Step)
	}
	wantCreature(t, g, bear, "after the discard (CR 514.2)", 2, 0)
}

// A creature only the effect keeps above 0 toughness dies after the
// discard, and that state-based action gives the active player priority
// and a second cleanup step (CR 514.3a).
func TestACreatureKeptAliveUntilEndOfTurnDiesAfterTheHandSizeDiscard(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	husk := pushCombatant(t, g, g.Seats[0], "Husk", 1, 1)
	pumpUntilEndOfTurn(g, husk, 2)
	if err := g.AddCounter(husk, "-1/-1", 1); err != nil {
		t.Fatal(err)
	}
	p := oweOneDiscard(t, g)
	if findCard(g, husk) == nil {
		t.Fatal("the creature died before the active player discarded (CR 514.1, 514.2)")
	}

	answerCleanupDiscard(t, g, p)
	if findCard(g, husk) != nil {
		t.Error("the creature outlived the effect that kept it alive")
	}
	if g.Turn.ActiveSeat != 0 || g.Turn.Step != StepCleanup || g.Turn.PriorityHolder != 0 {
		t.Fatalf("seat %d %s, priority %d; want seat 0 on priority in cleanup (CR 514.3a)",
			g.Turn.ActiveSeat, g.Turn.Step, g.Turn.PriorityHolder)
	}
	closeCleanupWindow(t, g)
	if n := cleanupStepsBegun(g); n != 2 {
		t.Errorf("%d cleanup steps, want 2", n)
	}
}

// With two active players (CR 805.4) the sweep waits for both discards.
func TestTheSweepWaitsForEveryHandSizeDiscard(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	advanceTo(t, g, StepPrecombatMain)
	bear := pushCombatant(t, g, g.Seats[g.Turn.ActiveSeat], "Bear", 2, 2)
	pumpUntilEndOfTurn(g, bear, 3)
	var team []*Player
	g.WithWriteLock(func() {
		for _, id := range g.activeTeamPlayersLocked() {
			team = append(team, g.playerByIDLocked(id))
		}
	})
	if len(team) != 2 {
		t.Fatalf("%d active players, want 2", len(team))
	}
	advanceTo(t, g, StepEnd)
	for _, p := range team {
		fillHandTo(t, g, p, 8)
	}
	advanceIntoCleanup(t, g)
	if len(g.DiscardPending) != 2 {
		t.Fatalf("pending = %v, want both players", g.DiscardPending)
	}
	answerCleanupDiscard(t, g, team[0])
	wantCreature(t, g, bear, "with one discard still owed", 5, 0)
	answerCleanupDiscard(t, g, team[1])
	wantCreature(t, g, bear, "after both", 2, 0)
}

// A table saved while the discard is owed finishes the step the same way,
// and so does one saved by a server that had already swept.
func TestRestoreWhileTheHandSizeDiscardIsOwed(t *testing.T) {
	for _, swept := range []bool{false, true} {
		g := newActiveGame(t)
		advanceTo(t, g, StepPrecombatMain)
		bear := pushCombatant(t, g, g.Seats[0], "Bear", 2, 2)
		pumpUntilEndOfTurn(g, bear, 3)
		if err := g.MarkDamage(bear, 4); err != nil {
			t.Fatal(err)
		}
		oweOneDiscard(t, g)
		if swept {
			g.WithWriteLock(func() { g.sweepTurnEndLocked() })
		}
		raw, err := json.Marshal(g.CaptureSnapshot())
		if err != nil {
			t.Fatal(err)
		}
		var snap GameSnapshot
		if err := json.Unmarshal(raw, &snap); err != nil {
			t.Fatal(err)
		}
		r, err := snap.Restore()
		if err != nil {
			t.Fatalf("Restore: %v", err)
		}
		if !swept {
			wantCreature(t, r, bear, "restored, discard owed", 5, 4)
		}
		answerCleanupDiscard(t, r, r.Seats[0])
		if r.Turn.ActiveSeat != 1 {
			t.Errorf("swept=%v: the turn did not end after the discard", swept)
		}
		wantCreature(t, r, bear, "restored, after the discard", 2, 0)
	}
}

// The sandbox can step past an unanswered discard. The turn still ends.
func TestSteppingPastAnOwedDiscardStillEndsTheTurnsEffects(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	bear := pushCombatant(t, g, g.Seats[0], "Bear", 2, 2)
	pumpUntilEndOfTurn(g, bear, 3)
	if err := g.MarkDamage(bear, 1); err != nil {
		t.Fatal(err)
	}
	oweOneDiscard(t, g)
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatalf("AdvanceStep: %v", err)
	}
	if g.Turn.ActiveSeat != 1 {
		t.Fatalf("still seat %d's %s", g.Turn.ActiveSeat, g.Turn.Step)
	}
	wantCreature(t, g, bear, "in the next turn", 2, 0)
}

// An ended turn asks about a commander before its cleanup step (CR
// 724.1c) and can then owe a discard. The answer gives nobody priority:
// the discard comes first (CR 514.1, 514.3).
func TestCommanderReturnYesWaitsForTheHandSizeDiscard(t *testing.T) {
	var commander uuid.UUID
	withEndTurnResolver(t, func(g *Game, _ *StackItem) {
		if err := g.DestroyPermanentForEffect(commander); err != nil {
			t.Fatalf("DestroyPermanentForEffect: %v", err)
		}
	})
	g := newActiveGame(t)
	active := g.Seats[0]
	advanceTo(t, g, StepPrecombatMain)
	commander = commanderOnBattlefield(g, active.ID, active.ID)
	bear := pushCombatant(t, g, active, "Bear", 2, 2)
	pumpUntilEndOfTurn(g, bear, 3)
	stop := pushEndTurnSpell(active)
	fillHandTo(t, g, active, 9)
	if err := g.CastSpell(active.ID, stop, CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	passUntilStackEmpty(t, g)
	prompts := commanderReturnPrompts(g)
	if len(prompts) != 1 || g.DiscardPending[active.ID] != 1 {
		t.Fatalf("%d commander prompts, pending %v; want one of each", len(prompts), g.DiscardPending)
	}
	if err := g.ResolveCommanderReturn(prompts[0].ID, active.ID, true); err != nil {
		t.Fatalf("ResolveCommanderReturn: %v", err)
	}
	if g.Turn.Step != StepCleanup || g.Turn.PriorityHolder != NoPriority {
		t.Errorf("%s, priority %d; want cleanup with nobody on priority until the discard", g.Turn.Step, g.Turn.PriorityHolder)
	}
	answerCleanupDiscard(t, g, active)
	if g.Turn.ActiveSeat != 1 {
		t.Errorf("the discard did not end the turn: seat %d, %s", g.Turn.ActiveSeat, g.Turn.Step)
	}
	wantCreature(t, g, bear, "after the discard", 2, 0)
}
