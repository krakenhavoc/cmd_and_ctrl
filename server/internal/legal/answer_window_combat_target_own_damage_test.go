package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// pass23 (#7457): Walking Ballista's "1 damage to any target" (declared
// ForTargets(DamageToTarget(0, 1)), no answer kind) took #7132's combat
// target match when it was aimed at the seat's own creature in the
// fight, so smart auto-pass stopped the seat in its own declare blockers
// and first-strike damage steps with nothing but a ping at its own
// attacker to hold the stop (pass23's audit, 12 windows in 72 games).
// Damage removes no creature from combat and prevents no combat damage,
// so a damage-only clause at the seat's own fighter answers nothing.

var ballista = game.Card{Name: "Walking Ballista", TypeLine: "Artifact Creature — Construct", ManaCost: "{X}{X}",
	Power: 2, Toughness: 2, OracleID: "4b515bb0-f275-4400-8032-3173b799ab40",
	Counters: map[string]int{game.CounterPlusOne: 2}}

func ballistaBoard(t *testing.T, blocked bool, step game.Step) (*kindBoard, uuid.UUID, uuid.UUID) {
	t.Helper()
	b, _, _, a := ownAttackBoard(t, blocked, step)
	bal := battlefieldCard(b.g, b.seat, ballista)
	givePriority(b.g, b.seat)
	return b, bal, a
}

func TestAnswersNowDamageAtYourOwnFighter(t *testing.T) {
	for _, step := range []game.Step{game.StepDeclareBlockers, game.StepFirstStrikeDamage} {
		for _, blocked := range []bool{false, true} {
			name := string(step) + ": your attacker, unblocked"
			if blocked {
				name = string(step) + ": your attacker, blocked"
			}
			t.Run(name, func(t *testing.T) {
				b, bal, a := ballistaBoard(t, blocked, step)
				got := targetVerdicts(t, legal.EnumerateFor(b.g, b.seat.ID), bal, legal.KindActivate)
				if got[a.String()] != "false" {
					t.Errorf("Ballista at your own attacker: answers_now %s, want false (all %v)", got[a.String()], got)
				}
				if blocked && got[b.otherBear.String()] != "true" {
					t.Errorf("Ballista at the blocker: answers_now %s, want true (all %v)", got[b.otherBear.String()], got)
				}
			})
		}
	}
	t.Run("an opponent's attacker at you", func(t *testing.T) {
		b, _, _ := combatTargetBoard(t)
		bal := battlefieldCard(b.g, b.seat, ballista)
		a := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
		b.attack(t, a, b.seat.ID)
		b.toBlockers(t, nil, b.seat)
		givePriority(b.g, b.seat)
		if v := targetVerdicts(t, legal.EnumerateFor(b.g, b.seat.ID), bal, legal.KindActivate)[a.String()]; v != "true" {
			t.Errorf("Ballista at an attacker at you: answers_now %s, want true", v)
		}
	})
}
