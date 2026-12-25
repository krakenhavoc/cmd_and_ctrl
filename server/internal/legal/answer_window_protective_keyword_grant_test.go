package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_protective_keyword_grant_test.go — #8086's other half,
// pass48. Crimson Acolyte's "{W}: Target creature gains protection from
// red until end of turn" and Ulrich's Kindred's "{3}{G}: Target Wolf or
// Werewolf gains indestructible until end of turn" declared their target
// entry and no answer kind, so each held a stop under every opponent's
// item in every step. The registry now declares `protect` on a row of
// hexproof, shroud or protection alone and `survive` on a row of
// indestructible alone (effects.ProtectiveKeywordGrantAnswers), as Mother
// of Runes and Giver of Runes declare by hand.

func crimsonAcolyte() game.Card {
	return game.Card{Name: "Crimson Acolyte", TypeLine: "Creature — Human Cleric", ManaCost: "{1}{W}",
		Power: 1, Toughness: 1, OracleID: "969626f0-19d9-47ae-8766-4d59269e389c"}
}

func ulrichsKindred() game.Card {
	return game.Card{Name: "Ulrich's Kindred", TypeLine: "Creature — Wolf", ManaCost: "{2}{R}",
		Power: 3, Toughness: 2, OracleID: "41fd1557-8dba-4bbf-9954-5c4f4f541812"}
}

func TestAnswersNowProtectiveKeywordGrantRow(t *testing.T) {
	t.Run("protection: an opponent's spell in their upkeep", func(t *testing.T) {
		b := newKindBoard(t, 1, false)
		lands(b.g, b.seat, "Plains", "Plains", 1)
		id := battlefieldCard(b.g, b.seat, crimsonAcolyte())
		advanceTo(t, b.g, game.StepUpkeep)
		pushSpellAW(b.g, b.active, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleOptVO})
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Crimson Acolyte", id, legal.KindActivate, verdict(false))
	})
	t.Run("protection: an opponent's burn at your creature", func(t *testing.T) {
		b := newKindBoard(t, 1, false)
		lands(b.g, b.seat, "Plains", "Plains", 1)
		id := battlefieldCard(b.g, b.seat, crimsonAcolyte())
		advanceTo(t, b.g, game.StepPrecombatMain)
		pushSpellAW(b.g, b.active, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleLightningBolt},
			game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		givePriority(b.g, b.seat)
		moves := legal.EnumerateFor(b.g, b.seat.ID)
		if !anyAnswersNow(movesFrom(moves, id, legal.KindActivate)) {
			t.Errorf("Crimson Acolyte: no move answers now under a Lightning Bolt at the seat's bear: %v", labels(moves))
		}
	})
	// The Kindred's target is an attacking Wolf or Werewolf, so its windows
	// are in the seat's own attack.
	kindredAttacking := func(t *testing.T) (*kindBoard, uuid.UUID) {
		t.Helper()
		b := newKindBoard(t, 0, false)
		lands(b.g, b.seat, "Forest", "Forest", 4)
		id := battlefieldCard(b.g, b.seat, ulrichsKindred())
		b.attack(t, id, b.other.ID)
		return b, id
	}
	t.Run("indestructible: an opponent's draw spell in your attack", func(t *testing.T) {
		b, id := kindredAttacking(t)
		pushSpellAW(b.g, b.other, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleOptVO})
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Ulrich's Kindred", id, legal.KindActivate, verdict(false))
	})
	t.Run("indestructible: an opponent's removal at your attacking wolf", func(t *testing.T) {
		b, id := kindredAttacking(t)
		pushSpellAW(b.g, b.other, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder},
			game.TargetRef{Kind: game.TargetCard, ID: id})
		givePriority(b.g, b.seat)
		moves := legal.EnumerateFor(b.g, b.seat.ID)
		if !anyAnswersNow(movesFrom(moves, id, legal.KindActivate)) {
			t.Errorf("Ulrich's Kindred: no move answers now under a Murder at itself: %v", labels(moves))
		}
	})
}
