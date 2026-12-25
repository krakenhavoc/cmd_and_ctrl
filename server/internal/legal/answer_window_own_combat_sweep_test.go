package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_own_combat_sweep_test.go — #8185: in the seat's own combat
// every attacking creature is its own (CR 508.1a), so Aetherize would
// bounce only the seat's own attack. With the stack empty it carries
// answers_now false, unless one of those attackers is blocked (bouncing it
// saves it). An opponent's attack, and a window with an item on the stack,
// keep #7842's reading.

// newOwnAetherizeBoard is newAetherizeBoard with the seat as the active
// player.
func newOwnAetherizeBoard(t *testing.T) (*kindBoard, uuid.UUID) {
	t.Helper()
	b := newKindBoard(t, 0, false)
	for range 4 {
		battlefieldCard(b.g, b.seat, basic("Island", "Island"))
	}
	id := handCard(b.seat, game.Card{Name: "Aetherize", TypeLine: "Instant", ManaCost: "{3}{U}", OracleID: oracleAetherizeES})
	return b, id
}

func TestAetherizeInYourOwnCombatAnswersNothing(t *testing.T) {
	t.Run("your declare attackers step", func(t *testing.T) {
		b, aeth := newOwnAetherizeBoard(t)
		b.attack(t, b.bear, b.other.ID)
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Aetherize", aeth, legal.KindCast, verdict(false))
	})
	t.Run("your declare blockers step, nothing blocked", func(t *testing.T) {
		b, aeth := newOwnAetherizeBoard(t)
		b.attack(t, b.bear, b.other.ID)
		b.toBlockers(t, map[uuid.UUID]uuid.UUID{}, b.other)
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Aetherize", aeth, legal.KindCast, verdict(false))
	})
}

func TestAetherizeKeepsNoVerdictWhereItCanStillMatter(t *testing.T) {
	t.Run("your blocked attacker, which it saves", func(t *testing.T) {
		b, aeth := newOwnAetherizeBoard(t)
		b.attack(t, b.bear, b.other.ID)
		b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.otherBear: b.bear}, b.other)
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Aetherize", aeth, legal.KindCast, nil)
	})
	t.Run("your attack, under an opponent's spell", func(t *testing.T) {
		b, aeth := newOwnAetherizeBoard(t)
		b.attack(t, b.bear, b.other.ID)
		pushSpellAW(b.g, b.other, game.Card{Name: "Their Shock", TypeLine: "Instant", ManaCost: "{R}"})
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Aetherize", aeth, legal.KindCast, nil)
	})
	t.Run("an opponent's attack", func(t *testing.T) {
		b, aeth := newAetherizeBoard(t)
		a := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
		b.attack(t, a, b.seat.ID)
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Aetherize", aeth, legal.KindCast, nil)
	})
}
