package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// own_declare_idle_test.go — #7991 (the owner's decision of 2026-12-24): in
// the seat's own declare attackers step with nothing attacking and the stack
// empty, a cast or activation with no verdict carries answers_now false. The
// postcombat main phase comes next (CR 508.8 skips blockers and damage).

// declareIdleBoard is the seat's board with Lightning Bolt and Hand Size
// Relic's draw row, at the step `step` of turn `offset` seats on.
func declareIdleBoard(t *testing.T, offset int) (*kindBoard, game.Card, game.Card) {
	t.Helper()
	b := newKindBoard(t, offset, false)
	lands(b.g, b.seat, "Mountain", "Mountain", 2)
	bolt := game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleLightningBolt}
	relic := game.Card{Name: "Hand Size Relic", TypeLine: "Artifact", ManaCost: "{2}", OracleID: oracleHandSizeRelic}
	return b, bolt, relic
}

func TestAnswersNowOwnDeclareAttackersWithNothingAttacking(t *testing.T) {
	for _, tc := range []struct {
		name   string
		offset int
		step   game.Step
		attack bool
		oppTop bool
		want   *bool
	}{
		{"own declare attackers, nothing attacking", 0, game.StepDeclareAttackers, false, false, verdict(false)},
		{"own declare attackers, an attacker declared", 0, game.StepDeclareAttackers, true, false, nil},
		{"own declare attackers under an opponent's spell", 0, game.StepDeclareAttackers, false, true, nil},
		{"own beginning of combat", 0, game.StepBeginCombat, false, false, nil},
		{"opponent's declare attackers, nothing attacking", 2, game.StepDeclareAttackers, false, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, boltCard, relicCard := declareIdleBoard(t, tc.offset)
			bolt := handCard(b.seat, boltCard)
			relic := battlefieldCard(b.g, b.seat, relicCard)
			if tc.attack {
				b.attack(t, b.bear, b.other.ID)
			} else {
				advanceTo(t, b.g, game.StepPrecombatMain)
				setStepOC(b.g, tc.step)
			}
			if tc.oppTop {
				pushSpellAW(b.g, b.other, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleOptVO})
			}
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			if tc.oppTop {
				// Under an opponent's item Bolt reads that item: only the
				// activation's verdict is pinned.
				wantVerdict(t, moves, "Hand Size Relic", relic, legal.KindActivate, tc.want)
				return
			}
			wantVerdict(t, moves, "Lightning Bolt", bolt, legal.KindCast, tc.want)
			wantVerdict(t, moves, "Hand Size Relic", relic, legal.KindActivate, tc.want)
		})
	}
}

// With no main phase left this turn, or mana floating that the step's end
// would empty, the move keeps its class.
func TestAnswersNowOwnDeclareAttackersThatCantWaitKeepsItsClass(t *testing.T) {
	for _, tc := range []struct {
		name string
		do   func(*game.Game, *game.Player)
	}{
		{"the seat skips its main phases this turn", func(g *game.Game, p *game.Player) {
			g.SkipThisTurnForEffect(p.ID, [16]byte{1}, game.SkipThisTurnMain, "Fatespinner")
		}},
		{"floating mana", func(g *game.Game, p *game.Player) {
			p.ManaPool.AddMana(game.ManaToken{Color: "R"})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, boltCard, _ := declareIdleBoard(t, 0)
			bolt := handCard(b.seat, boltCard)
			advanceTo(t, b.g, game.StepPrecombatMain)
			setStepOC(b.g, game.StepDeclareAttackers)
			b.g.WithWriteLock(func() { tc.do(b.g, b.seat) })
			givePriority(b.g, b.seat)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Lightning Bolt", bolt, legal.KindCast, nil)
		})
	}
}

// #8109: every attacker has left combat in the declare attackers step
// (here exiled), so the declare blockers step still happens (CR 508.8)
// with nothing attacking (CR 506.4). A move with no verdict answers
// nothing there either. With the attacker still in combat it keeps its
// class.
func TestAnswersNowOwnDeclareBlockersAfterEveryAttackerLeft(t *testing.T) {
	for _, removed := range []bool{true, false} {
		name := "attacker still attacking"
		var want *bool
		if removed {
			name, want = "every attacker exiled", verdict(false)
		}
		t.Run(name, func(t *testing.T) {
			b, boltCard, relicCard := declareIdleBoard(t, 0)
			bolt := handCard(b.seat, boltCard)
			relic := battlefieldCard(b.g, b.seat, relicCard)
			b.attack(t, b.bear, b.other.ID)
			// The seat's pass locks the attack in (CR 508.1); the
			// removal comes after, in the step's priority round.
			if err := b.g.PassPriority(); err != nil {
				t.Fatalf("PassPriority: %v", err)
			}
			if removed {
				var err error
				b.g.WithWriteLock(func() { err = b.g.ExileCardForEffect(b.bear) })
				if err != nil {
					t.Fatalf("exile the attacker: %v", err)
				}
			}
			if removed {
				// Nobody is attacked any more, so nobody declares.
				advanceTo(t, b.g, game.StepDeclareBlockers)
			} else {
				b.toBlockers(t, nil, b.other)
			}
			if b.g.Turn.Step != game.StepDeclareBlockers {
				t.Fatalf("at %s, want declare blockers (attackers were declared, CR 508.8)", b.g.Turn.Step)
			}
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			wantVerdict(t, moves, "Hand Size Relic", relic, legal.KindActivate, want)
			if removed {
				// With the attacker in combat, Bolt at the seat's own
				// unblocked attacker is false by #7299's rule, so only
				// the relic is the control.
				wantVerdict(t, moves, "Lightning Bolt", bolt, legal.KindCast, want)
			}
		})
	}
}

// #8108: turning a face-down creature face up is a special action, and it
// reads #7991's verdict as a cast does: false in the seat's own declare
// attackers step with nothing attacking, absent in its main phase.
func TestAnswersNowOwnDeclareIdleTurnFaceUp(t *testing.T) {
	for _, tc := range []struct {
		name string
		step game.Step
		want *bool
	}{
		{"own declare attackers, nothing attacking", game.StepDeclareAttackers, verdict(false)},
		{"own precombat main", game.StepPrecombatMain, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, _, _ := declareIdleBoard(t, 0)
			withMorphCast(t, "{R}")
			down := battlefieldCard(b.g, b.seat, morphCreature())
			b.g.WithWriteLock(func() {
				for i := range b.g.Battlefield.Cards {
					if b.g.Battlefield.Cards[i].InstanceID == down {
						b.g.Battlefield.Cards[i].SetFaceDown(game.FaceDownMorphed)
					}
				}
			})
			advanceTo(t, b.g, game.StepPrecombatMain)
			setStepOC(b.g, tc.step)
			givePriority(b.g, b.seat)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			if n := len(specialActionsOf(moves, down)); n != 1 {
				t.Fatalf("want one turn-face-up move, got %d: %v", n, labels(moves))
			}
			wantVerdict(t, moves, "turn face up", down, legal.KindSpecialAction, tc.want)
		})
	}
}
