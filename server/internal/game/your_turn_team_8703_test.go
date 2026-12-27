package game

import (
	"testing"

	"github.com/google/uuid"
)

// your_turn_team_8703_test.go: "your turn" under shared team turns
// (#8703, ADR 0248 §7). CR 805.4a makes the team active, so its turn is
// each teammate's turn. At an Emperor table each player takes their own
// turn (CR 809.4), so there it is the active seat's alone.

func TestYourTurnGatesCoverBothTeammates(t *testing.T) {
	const dosan = "test-8703-dosan"
	withCatalogCastTimings(t, dosan, CastTimingRule{
		Timing: TimingYourTurnOnly, Affects: TimingAffectsEachPlayer, Label: "only during their own turns",
	})
	withCatalogActivationTimings(t, dosan, ActivationTiming{
		Timing: TimingYourTurnOnly, Covers: alwaysCovers, Label: "only during their own turns",
	})
	gates := []struct {
		name string
		step Step
		open func(g *Game, p *Player) bool
	}{
		{"cast only during your turn", StepUpkeep, func(g *Game, p *Player) bool {
			return g.CastTimingOpenLocked(p.ID, Card{TypeLine: "Instant", Owner: p.ID, Controller: p.ID}, ZoneHand, nil)
		}},
		{"an offer during your turn", StepUpkeep, func(g *Game, p *Player) bool {
			return GrantedAlternativeCost{YourTurnOnly: true}.gatedOn(g, p.ID, &Card{})
		}},
		{"the first spell of your turn", StepUpkeep, func(g *Game, p *Player) bool {
			return GrantedAlternativeCost{FirstSpellOnOwnTurn: true}.gatedOn(g, p.ID, &Card{})
		}},
		{"your declare blockers step", StepDeclareBlockers, func(g *Game, p *Player) bool { return g.sneakWindowOpenLocked(p.ID) }},
		{"your draw step", StepDraw, func(g *Game, p *Player) bool {
			delete(g.DrawnThisStep, p.ID)
			return g.FirstDrawInOwnDrawStepForEffect(p.ID)
		}},
		{"your end step is ahead", StepUpkeep, func(g *Game, p *Player) bool { return g.endStepOfTurnStillAheadLocked(p.ID) }},
		{"until the end of your next turn", StepUpkeep, func(g *Game, p *Player) bool {
			return g.phaseInBarredLocked(&Card{PhaseInBarredThroughPlayer: p.ID, PhaseInBarredThroughTurn: g.turnsBegunForLocked(p.ID)})
		}},
	}
	for _, table := range []struct {
		name     string
		game     *Game
		mateTurn bool
	}{{"Two-Headed Giant", newTwoHeadedGiantGame(t), true}, {"Emperor", newEmperorGame(t), false}} {
		g := table.game
		active, mate, opp := emperorSides(t, g)
		timingSource(g, active, "Test Dosan", dosan)
		g.WithWriteLock(func() {
			for _, gate := range gates {
				g.Turn.Step = gate.step
				for _, who := range []struct {
					name string
					p    *Player
					want bool
				}{{"active seat", active, true}, {"teammate", mate, table.mateTurn}, {"opponent", opp, false}} {
					if got := gate.open(g, who.p); got != who.want {
						t.Errorf("%s, %s: %s = %v, want %v", table.name, gate.name, who.name, got, who.want)
					}
				}
			}
		})
	}
}

// "Each opponent's end step" is either opponent's, and never your team's.
func TestOpponentsEndStepAtATwoHeadedGiantTable(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	g.WithWriteLock(func() {
		g.Turn.Step = StepEnd
		for i, want := range []bool{false, false, true, true} {
			if got := g.opponentsEndStepLocked(g.Seats[i].ID); got != want {
				t.Errorf("seat %d: an opponent's end step = %v, want %v", i, got, want)
			}
		}
	})
}

// Each teammate attacks on the team's turn, and each attack is its
// controller's: neither is credited with the other's, this turn or as
// "your last turn" once it is over.
func TestTeammatesAttacksAreTheirOwn(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	me, mate, near, far := g.Seats[0], g.Seats[1], g.Seats[2], g.Seats[3]
	mine, theirs := uuid.New(), uuid.New()
	g.WithWriteLock(func() {
		g.TurnTally.Attacks = []AttackRecord{
			{Attacker: mine, Controller: me.ID, Defender: near.ID},
			{Attacker: theirs, Controller: mate.ID, Defender: far.ID},
		}
		for _, p := range []*Player{me, mate} {
			if got := g.DistinctAttackersThisTurn(p.ID); got != 1 {
				t.Errorf("%s attacked with %d creatures, want 1", p.Name, got)
			}
		}
		if !g.AttackedWithObjectThisTurn(mate.ID, theirs, 0) || g.AttackedWithObjectThisTurn(mate.ID, mine, 0) {
			t.Error("the teammate attacked with their own creature only")
		}
		if !g.AttackedYouOrYourPlaneswalkerThisTurn(mate.ID, far.ID) || g.AttackedYouOrYourPlaneswalkerThisTurn(mate.ID, near.ID) {
			t.Error("the teammate attacked seat 3 and not seat 2")
		}
		g.recordLastTurnAttacksLocked()
		if !g.AttackedYouDuringTheirLastTurn(mate.ID, far.ID) || g.AttackedYouDuringTheirLastTurn(mate.ID, near.ID) ||
			!g.AttackedYouDuringTheirLastTurn(me.ID, near.ID) || g.AttackedYouDuringTheirLastTurn(me.ID, far.ID) {
			t.Errorf("last turn's attacks: %+v and %+v", me.LastTurnAttacks, mate.LastTurnAttacks)
		}
	})
}

// CR 702.179d: speed rises when an opponent loses life "during your turn",
// so both teammates' speeds rise on the team's turn.
func TestBothTeammatesSpeedRisesOnTheTeamsTurn(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	advanceToStepOfSeat(t, g, 0, StepPrecombatMain)
	for _, p := range g.Seats {
		pushSpeedPermanent(t, g, p)
	}
	g.RunStateChecksForTest()
	loseLife(t, g, g.Seats[2].ID, 1)
	got := map[uuid.UUID]int{}
	for _, it := range g.PendingTriggers {
		if it != nil && it.Body == speedIncreaseBody.Key() {
			got[it.Controller]++
		}
	}
	for i, want := range []int{1, 1, 0, 0} {
		if n := got[g.Seats[i].ID]; n != want {
			t.Errorf("seat %d: %d speed triggers, want %d", i, n, want)
		}
	}
}
