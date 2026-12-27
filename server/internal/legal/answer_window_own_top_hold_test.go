package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_own_top_hold_test.go — #7434. With the seat's own trigger
// on top of the stack (since #7859, whatever is below it), smart auto-pass
// holds the own-stack carve-out only for a play the trigger would change
// or lose (the owner's decision of 2026-12-18 on #6999). A move that
// matched only through the combat (Boros Reckoner's first strike while it
// attacks) is neither: once the trigger resolves the seat gets priority
// again in the same step (CR 117.3b), where the combat still matches it.
// pass21's audit counted 24 such stops in 72 games, Boros Reckoner's
// under the seat's own Frontier Warmonger attack triggers the most.

func strikerVerdict(t *testing.T, g *game.Game, seat *game.Player, source uuid.UUID, kind legal.Kind) string {
	t.Helper()
	givePriority(g, seat)
	moves := legal.EnumerateFor(g, seat.ID)
	got := movesFrom(moves, source, kind)
	if len(got) == 0 {
		t.Fatalf("no %s move from %s: %v", kind, source, labels(moves))
	}
	return verdictString(got[0].AnswersNow)
}

// strikerAttackBoard is the seat's own declare attackers step with its
// first-strike creature attacking.
func strikerAttackBoard(t *testing.T) (b *kindBoard, striker uuid.UUID) {
	t.Helper()
	b = newKindBoard(t, 0, false)
	striker = battlefieldCard(b.g, b.seat, grantCreature("Striker", game.Pump{Keywords: []string{"first strike"}}))
	b.attack(t, striker, b.other.ID)
	return b, striker
}

func TestAnswersNowOwnTriggerOnTopHoldsNoCombatMatch(t *testing.T) {
	b, striker := strikerAttackBoard(t)
	if got := strikerVerdict(t, b.g, b.seat, striker, legal.KindActivate); got != "true" {
		t.Fatalf("first strike on your attacker, empty stack: answers_now %s, want true", got)
	}
	pushAbilityAW(b.g, b.seat, b.bear, game.StackItemTriggered, "Warmonger — the attacking creature gains menace", nil)
	if got := strikerVerdict(t, b.g, b.seat, striker, legal.KindActivate); got != "false" {
		t.Errorf("first strike on your attacker under your own attack trigger: answers_now %s, want false", got)
	}
}

// TestAnswersNowOwnTriggerOverAnOpponentsItem: since #7859 an opponent's
// item below changes nothing. Since #7924 the opponent's harmless item
// holds nothing once it is on top either: the combat matches again, in the
// same step, on the empty stack.
func TestAnswersNowOwnTriggerOverAnOpponentsItem(t *testing.T) {
	b, striker := strikerAttackBoard(t)
	theirs := battlefieldCard(b.g, b.other, creature("Their Bear", "{1}{G}", 2, 2))
	below := pushAbilityAW(b.g, b.other, theirs, game.StackItemTriggered, "Their Bear — an attack trigger", nil)
	mine := pushAbilityAW(b.g, b.seat, b.bear, game.StackItemTriggered, "Warmonger — the attacking creature gains menace", nil)
	if got := strikerVerdict(t, b.g, b.seat, striker, legal.KindActivate); got != "false" {
		t.Errorf("first strike under your own trigger over an opponent's: answers_now %s, want false", got)
	}
	b.g.WithWriteLock(func() { delete(b.g.StackMeta, mine) })
	if got := strikerVerdict(t, b.g, b.seat, striker, legal.KindActivate); got != "false" {
		t.Errorf("first strike once your own trigger has resolved, under their harmless trigger: answers_now %s, want false", got)
	}
	b.g.WithWriteLock(func() { delete(b.g.StackMeta, below) })
	if got := strikerVerdict(t, b.g, b.seat, striker, legal.KindActivate); got != "true" {
		t.Errorf("first strike once both triggers have resolved: answers_now %s, want true", got)
	}
}

// TestAnswersNowOwnTriggerAtYourPermanentKeepsTheSave: your own trigger
// aimed at your own creature is a play it would lose, so a save keeps
// its verdict.
func TestAnswersNowOwnTriggerAtYourPermanentKeepsTheSave(t *testing.T) {
	b, striker := strikerAttackBoard(t)
	pushAbilityAW(b.g, b.seat, b.bear, game.StackItemTriggered, "Own Trigger — destroy target creature", nil,
		game.TargetRef{Kind: game.TargetCard, ID: striker})
	if got := strikerVerdict(t, b.g, b.seat, striker, legal.KindActivate); got != "true" {
		t.Errorf("first strike under your own trigger aimed at your creature: answers_now %s, want true", got)
	}
}
