package game

import (
	"testing"

	"github.com/google/uuid"
)

// team_skip_counts_test.go: CR 805.8 counted once per team at a
// Two-Headed Giant table (ADR 0248 §7, checked against the pinned CR,
// 2026-09-25): "If an effect causes a player to skip a step, phase, or
// turn, that player's team does so. If a single effect causes more than
// one player on the same team to add or skip the same step, phase, or
// turn, that team adds or skips only that step, phase, or turn."
// Seats 0 (primary) and 1 are team 1, seats 2 (primary) and 3 team 2.

func scopedModCount(g *Game, kind ModKind) int {
	n := 0
	g.ReadSnapshot(func() {
		for _, e := range g.ScopedEffects {
			for _, m := range e.Mods {
				if m.Kind == kind {
					n++
				}
			}
		}
	})
	return n
}

// One effect making both of team 2's players skip their next combat
// phase skips one of the team's combat phases: one record. Two effects
// skip two.
func TestCR8058OneEffectSkipsOneCombatPhaseForATeam(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	team2 := []uuid.UUID{g.Seats[2].ID, g.Seats[3].ID}
	g.WithWriteLock(func() {
		if !g.SkipNextCombatPhaseForPlayersForEffect(team2, uuid.New(), "each opponent skips their next combat phase") {
			t.Fatal("no record was written")
		}
	})
	if n := scopedModCount(g, ModSkipNextCombatPhase); n != 1 {
		t.Errorf("one effect over both teammates wrote %d next-combat skips, want 1", n)
	}
	g.WithWriteLock(func() {
		g.SkipNextCombatPhaseThisTurnForPlayersForEffect(team2, uuid.New(), "skip their next combat phase this turn")
		g.SkipCombatPhasesOfNextTurnForPlayersForEffect(team2, uuid.New(), "skip all combat phases of their next turn")
	})
	if n := scopedModCount(g, ModSkipNextCombatPhase); n != 2 {
		t.Errorf("after a this-turn skip, %d next-combat skips, want 2", n)
	}
	if n := scopedModCount(g, ModSkipCombatPhases); n != 1 {
		t.Errorf("one effect over both teammates wrote %d all-combat skips, want 1", n)
	}
	// Two separate effects, one per teammate, are two skips.
	g.WithWriteLock(func() {
		g.SkipNextCombatPhaseForEffect(g.Seats[2].ID, uuid.New(), "first")
		g.SkipNextCombatPhaseForEffect(g.Seats[3].ID, uuid.New(), "second")
	})
	if n := scopedModCount(g, ModSkipNextCombatPhase); n != 4 {
		t.Errorf("two more effects gave %d next-combat skips, want 4", n)
	}
}

// At a free-for-all table the players-form writes one record per player.
func TestSkipNextCombatPhaseForPlayersAtAFreeForAllTable(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	g.WithWriteLock(func() {
		g.SkipNextCombatPhaseForPlayersForEffect([]uuid.UUID{g.Seats[2].ID, g.Seats[3].ID}, uuid.New(), "each opponent")
	})
	if n := scopedModCount(g, ModSkipNextCombatPhase); n != 2 {
		t.Errorf("%d records, want one per player (2)", n)
	}
}

// CR 805.4, 805.8: the team's untap step is each of its players' "next
// untap step". A creature marked "doesn't untap during seat 0's next
// untap step" that seat 1, seat 0's teammate, now controls stays tapped
// in team 1's untap step, and the marker is spent by that one step: the
// team's next untap step untaps it. Before, the teammate's set was read
// for seat 1's step alone and the creature untapped.
func TestATeammatesUntapStepIsTheTeamsForAMarkerNamingEitherPlayer(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	active, mate := g.Seats[0].ID, g.Seats[1].ID
	bear := pushTappedPermanent(g, mate, "Bear", "", "Creature", true)
	g.WithWriteLock(func() {
		if err := g.SkipNextUntapStepsForEffect(bear, active, 1); err != nil {
			t.Fatal(err)
		}
	})
	g.WithWriteLock(func() { g.performUntapStepLocked(0) })
	if !cardByIDForUntapTest(g, bear).Tapped {
		t.Fatal("the teammate's creature untapped in the step its marker names")
	}
	g.WithWriteLock(func() { g.performUntapStepLocked(0) })
	if cardByIDForUntapTest(g, bear).Tapped {
		t.Error("the marker was not spent by the team's untap step: the creature is still tapped")
	}
}

// A two-step marker keyed to the teammate counts the team's untap steps
// one each: two steps, not one.
func TestATeamUntapStepCountsOnceForATwoStepMarker(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	mate := g.Seats[1].ID
	land := pushTappedPermanent(g, mate, "Ridge", "", "Land", true)
	g.WithWriteLock(func() {
		if err := g.SkipNextUntapStepsForEffect(land, mate, 2); err != nil {
			t.Fatal(err)
		}
	})
	for step := 1; step <= 2; step++ {
		g.WithWriteLock(func() { g.performUntapStepLocked(0) })
		if !cardByIDForUntapTest(g, land).Tapped {
			t.Fatalf("the land untapped in team untap step %d of its two", step)
		}
	}
	g.WithWriteLock(func() { g.performUntapStepLocked(0) })
	if cardByIDForUntapTest(g, land).Tapped {
		t.Error("the land is still tapped after its two untap steps")
	}
}

// Blinding Beam's "Creatures don't untap during target player's next
// untap step", aimed at the primary player, keeps the teammate's
// creatures tapped in the team's untap step too, and is spent by it.
func TestAPlayerWideUntapSkipOnEitherTeammateCoversTheTeamsStep(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	active, mate := g.Seats[0].ID, g.Seats[1].ID
	mine := pushTappedPermanent(g, active, "Bear", "", "Creature", true)
	theirs := pushTappedPermanent(g, mate, "Wolf", "", "Creature", true)
	g.WithWriteLock(func() {
		if !g.SkipNextUntapStepForPlayerForEffect(active, uuid.New(), []string{"creature"}, true, "Blinding Beam") {
			t.Fatal("no record was written")
		}
	})
	g.WithWriteLock(func() { g.performUntapStepLocked(0) })
	for _, id := range []uuid.UUID{mine, theirs} {
		if !cardByIDForUntapTest(g, id).Tapped {
			t.Errorf("creature %v untapped in the team's untap step Blinding Beam names", id)
		}
	}
	if n := scopedModCount(g, ModSkipNextUntapStep); n != 0 {
		t.Errorf("%d player-wide skips left after the step, want 0", n)
	}
}

// At a free-for-all table a marker naming another player's untap step
// does not hold in the active player's.
func TestAMarkerNamingAnotherPlayerAtAFreeForAllTable(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	bear := pushTappedPermanent(g, g.Seats[0].ID, "Bear", "", "Creature", true)
	g.WithWriteLock(func() {
		if err := g.SkipNextUntapStepsForEffect(bear, g.Seats[1].ID, 1); err != nil {
			t.Fatal(err)
		}
	})
	g.WithWriteLock(func() { g.performUntapStepLocked(0) })
	if cardByIDForUntapTest(g, bear).Tapped {
		t.Error("a marker naming seat 1's step held in seat 0's")
	}
}
