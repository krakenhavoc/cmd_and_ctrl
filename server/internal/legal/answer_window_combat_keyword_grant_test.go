package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_combat_keyword_grant_test.go — #8086, pass44. Sunhome,
// Fortress of the Legion's "{2}{R}{W}, {T}: Target creature gains double
// strike until end of turn" declared its target entry and no answer kind,
// so it held a stop under every opponent's item in every step. The
// registry now declares `combat_grant` on such rows
// (effects.CombatKeywordGrantRow): they stop where a combat involves the
// seat and no longer under an opponent's item outside it.

func sunhome() game.Card {
	return game.Card{Name: "Sunhome, Fortress of the Legion", TypeLine: "Land",
		OracleID: "a9f8344c-1705-4254-81d6-aa05e0c69c29"}
}

// sunhomeBoard is a kindBoard with Sunhome and the mana for it.
func sunhomeBoard(t *testing.T, offset int) (*kindBoard, uuid.UUID) {
	t.Helper()
	b := newKindBoard(t, offset, false)
	lands(b.g, b.seat, "Mountain", "Mountain", 2)
	lands(b.g, b.seat, "Plains", "Plains", 2)
	return b, battlefieldCard(b.g, b.seat, sunhome())
}

func TestAnswersNowCombatKeywordGrantRow(t *testing.T) {
	t.Run("an opponent's spell in their upkeep", func(t *testing.T) {
		b, id := sunhomeBoard(t, 1)
		advanceTo(t, b.g, game.StepUpkeep)
		pushSpellAW(b.g, b.active, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}"})
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Sunhome", id, legal.KindActivate, verdict(false))
	})
	t.Run("an opponent's removal at your creature", func(t *testing.T) {
		b, id := sunhomeBoard(t, 1)
		advanceTo(t, b.g, game.StepPrecombatMain)
		pushSpellAW(b.g, b.active, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}"},
			game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Sunhome", id, legal.KindActivate, verdict(false))
	})
	t.Run("your creature blocking", func(t *testing.T) {
		b, id := sunhomeBoard(t, 1)
		attacker := battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3))
		b.attack(t, attacker, b.seat.ID)
		b.toBlockers(t, map[uuid.UUID]uuid.UUID{b.bear: attacker}, b.seat)
		givePriority(b.g, b.seat)
		moves := legal.EnumerateFor(b.g, b.seat.ID)
		if !anyAnswersNow(movesFrom(moves, id, legal.KindActivate)) {
			t.Errorf("Sunhome: no move answers now with the seat's bear blocking: %v", labels(moves))
		}
	})
	t.Run("your own attack", func(t *testing.T) {
		b, id := sunhomeBoard(t, 0)
		b.attack(t, b.bear, b.other.ID)
		givePriority(b.g, b.seat)
		moves := legal.EnumerateFor(b.g, b.seat.ID)
		if !anyAnswersNow(movesFrom(moves, id, legal.KindActivate)) {
			t.Errorf("Sunhome: no move answers now in the seat's own attack: %v", labels(moves))
		}
	})
}

func anyAnswersNow(moves []legal.Move) bool {
	for _, m := range moves {
		if m.AnswersNow != nil && *m.AnswersNow {
			return true
		}
	}
	return false
}
