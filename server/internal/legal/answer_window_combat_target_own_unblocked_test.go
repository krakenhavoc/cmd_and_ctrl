package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// #7132's combat target match reached the seat's own unblocked attacker:
// Whisk Away (it declares remove) aimed at it matched in the seat's own
// declare blockers and first-strike damage steps, and smart auto-pass
// stopped there. An unblocked attacker is dealt no combat damage
// (CR 510.1a) and removing it from the fight takes its damage away, so a
// removal aimed only at it answers nothing there (passaudit10: Swords to
// Plowshares, Pongify, Beast Within and Rapid Hybridization on the
// seat's own attackers). Labyrinth of Skophos declares nothing, and an
// undeclared row could be a pump, which is a play on an unblocked
// attacker (ADR 0009's #7261 amendment), so it keeps #7132's match.

// ownAttackBoard is combatTargetBoard with the seat active, a first
// striker of its attacking another player, and the game in `step`. It
// returns the attacker too.
func ownAttackBoard(t *testing.T, blocked bool, step game.Step) (*kindBoard, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	b, lab, whisk := combatTargetBoardAt(t, 0)
	a := battlefieldCard(b.g, b.seat, firstStriker)
	b.attack(t, a, b.other.ID)
	blocks := map[uuid.UUID]uuid.UUID{}
	if blocked {
		blocks[b.otherBear] = a
	}
	b.toBlockers(t, blocks, b.other)
	if step != game.StepDeclareBlockers {
		advanceTo(t, b.g, step)
	}
	givePriority(b.g, b.seat)
	return b, lab, whisk, a
}

// combatTargetBoardAt is combatTargetBoard for the seat `offset` places
// after the active player.
func combatTargetBoardAt(t *testing.T, offset int) (*kindBoard, uuid.UUID, uuid.UUID) {
	t.Helper()
	b := newKindBoard(t, offset, false)
	lab := battlefieldCard(b.g, b.seat, labyrinthOfSkophos)
	for i := 0; i < 4; i++ {
		battlefieldCard(b.g, b.seat, basic("Island", "Island"))
	}
	whisk := whiskAway
	whisk.InstanceID = uuid.New()
	whisk.Owner, whisk.Controller = b.seat.ID, b.seat.ID
	b.seat.Hand.PushTop(whisk)
	return b, lab, whisk.InstanceID
}

func TestAnswersNowRemovalOnYourOwnUnblockedAttacker(t *testing.T) {
	for _, step := range []game.Step{game.StepDeclareBlockers, game.StepFirstStrikeDamage} {
		t.Run(string(step)+": your attacker, unblocked", func(t *testing.T) {
			b, lab, whisk, a := ownAttackBoard(t, false, step)
			moves := legal.EnumerateFor(b.g, b.seat.ID)
			got := targetVerdicts(t, moves, whisk, legal.KindCast)
			if got[a.String()] != "false" {
				t.Errorf("Whisk Away on your unblocked attacker: answers_now %s, want false (all %v)", got[a.String()], got)
			}
			// An undeclared row keeps #7132's match: it could be a pump.
			if v := targetVerdicts(t, moves, lab, legal.KindActivate)[a.String()]; v != "true" {
				t.Errorf("Labyrinth of Skophos on your unblocked attacker: answers_now %s, want true", v)
			}
		})
		t.Run(string(step)+": your attacker, blocked", func(t *testing.T) {
			b, _, whisk, a := ownAttackBoard(t, true, step)
			got := targetVerdicts(t, legal.EnumerateFor(b.g, b.seat.ID), whisk, legal.KindCast)
			if got[a.String()] != "true" || got[b.otherBear.String()] != "true" {
				t.Errorf("Whisk Away in your blocked fight: verdicts by target %v, want true on both", got)
			}
		})
	}
	t.Run("an opponent's unblocked attacker at you", func(t *testing.T) {
		b, _, whisk := combatTargetBoard(t)
		a := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
		b.attack(t, a, b.seat.ID)
		b.toBlockers(t, nil, b.seat)
		givePriority(b.g, b.seat)
		if v := targetVerdicts(t, legal.EnumerateFor(b.g, b.seat.ID), whisk, legal.KindCast)[a.String()]; v != "true" {
			t.Errorf("Whisk Away on an unblocked attacker at you: answers_now %s, want true", v)
		}
	})
}
