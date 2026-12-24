package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_empty_sweep_test.go — #7842: Aetherize ("Return all
// attacking creatures to their owner's hand") declares remove with a
// sweep of attacking creatures. With nothing attacking it removes
// nothing, so it carries answers_now false; once a creature attacks it
// has no verdict, as before (Q1).

const oracleAetherizeES = "7c779721-cd1b-4696-9ae9-68ccc284ed2a"

func newAetherizeBoard(t *testing.T) (*kindBoard, uuid.UUID) {
	t.Helper()
	b := newKindBoard(t, 1, false)
	for range 4 {
		battlefieldCard(b.g, b.seat, basic("Island", "Island"))
	}
	id := handCard(b.seat, game.Card{Name: "Aetherize", TypeLine: "Instant", ManaCost: "{3}{U}", OracleID: oracleAetherizeES})
	return b, id
}

func TestAetherizeWithNothingAttackingAnswersNothing(t *testing.T) {
	t.Run("under an opponent's spell in their main phase", func(t *testing.T) {
		b, aeth := newAetherizeBoard(t)
		advanceTo(t, b.g, game.StepPrecombatMain)
		pushSpellAW(b.g, b.active, creature("Their Bear", "{1}{G}", 2, 2))
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Aetherize", aeth, legal.KindCast, verdict(false))
	})
	t.Run("at an opponent's end step, empty stack", func(t *testing.T) {
		b, aeth := newAetherizeBoard(t)
		advanceTo(t, b.g, game.StepEnd)
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Aetherize", aeth, legal.KindCast, verdict(false))
	})
	t.Run("an opponent declared no attackers", func(t *testing.T) {
		b, aeth := newAetherizeBoard(t)
		advanceTo(t, b.g, game.StepDeclareAttackers)
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Aetherize", aeth, legal.KindCast, verdict(false))
	})
}

func TestAetherizeWithAnAttackerKeepsNoVerdict(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target func(b *kindBoard) uuid.UUID
	}{
		{"an attacker at you", func(b *kindBoard) uuid.UUID { return b.seat.ID }},
		// Aetherize bounces every attacker, so another player's fight is
		// still one it changes; Q1 leaves removal its windows.
		{"an attacker at another player", func(b *kindBoard) uuid.UUID { return b.other.ID }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, aeth := newAetherizeBoard(t)
			a := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
			b.attack(t, a, tc.target(b))
			givePriority(b.g, b.seat)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Aetherize", aeth, legal.KindCast, nil)
		})
	}
}
