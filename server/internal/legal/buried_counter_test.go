package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// buried_counter_test.go — #7906 (the owner's decision of 2026-12-24): a
// counter whose every target is an opponent's item under their items that
// threaten nothing carries answers_now false until that item is on top, or
// a threatening item lands above it. A move aimed at the top item keeps its
// verdict.

// counterVerdictAt is the verdict of `card`'s cast aimed at stack item
// `target`, and whether such a cast is offered.
func counterVerdictAt(t *testing.T, g *game.Game, seat *game.Player, card, target uuid.UUID) (string, bool) {
	t.Helper()
	for _, m := range movesFrom(legal.EnumerateFor(g, seat.ID), card, legal.KindCast) {
		if paramsName(m, target) {
			return verdictString(m.AnswersNow), true
		}
	}
	return "", false
}

func TestAnswersNowCounterWaitsUnderHarmlessTriggers(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
	divination := game.Card{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}"}
	board := func(t *testing.T) *kindBoard {
		b := newKindBoard(t, 1, false)
		advanceTo(t, b.g, game.StepPrecombatMain)
		lands(b.g, b.seat, "Island", "Island", 3)
		return b
	}
	harmless := func(b *kindBoard, by *game.Player) uuid.UUID {
		src := battlefieldCard(b.g, by, creature("Cast Trigger Source", "{1}{R}", 1, 1))
		return pushAbilityAW(b.g, by, src, game.StackItemTriggered, "Cast Trigger Source — whenever a player casts a spell", nil)
	}

	t.Run("under the caster's trigger, the counter waits", func(t *testing.T) {
		b := board(t)
		cs := handCard(b.seat, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: oracleCounterspell})
		spell := pushSpellAW(b.g, b.active, divination)
		harmless(b, b.active)
		harmless(b, b.other)
		givePriority(b.g, b.seat)
		if got, ok := counterVerdictAt(t, b.g, b.seat, cs, spell); !ok || got != "false" {
			t.Errorf("Counterspell at Divination under two harmless triggers: answers_now %s (offered %v), want false", got, ok)
		}
	})
	t.Run("with the spell on top, the counter stops as before", func(t *testing.T) {
		b := board(t)
		cs := handCard(b.seat, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: oracleCounterspell})
		harmless(b, b.active)
		spell := pushSpellAW(b.g, b.active, divination)
		givePriority(b.g, b.seat)
		if got, ok := counterVerdictAt(t, b.g, b.seat, cs, spell); !ok || got != "absent" {
			t.Errorf("Counterspell at Divination on top: answers_now %s (offered %v), want absent", got, ok)
		}
	})
	t.Run("a threatening item above the spell ends the wait", func(t *testing.T) {
		b := board(t)
		cs := handCard(b.seat, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: oracleCounterspell})
		spell := pushSpellAW(b.g, b.active, divination)
		harmless(b, b.active)
		pushSpellAW(b.g, b.other, murder, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
		givePriority(b.g, b.seat)
		if got, ok := counterVerdictAt(t, b.g, b.seat, cs, spell); !ok || got == "false" {
			t.Errorf("Counterspell at Divination under Murder on your creature: answers_now %s (offered %v), want it kept", got, ok)
		}
	})
	t.Run("a counter that can target the top item keeps that stop", func(t *testing.T) {
		b := board(t)
		st := handCard(b.seat, stifle())
		spell := pushSpellAW(b.g, b.active, divination)
		top := harmless(b, b.active)
		givePriority(b.g, b.seat)
		moves := movesFrom(legal.EnumerateFor(b.g, b.seat.ID), st, legal.KindCast)
		var atTop bool
		for _, m := range moves {
			if paramsName(m, top) {
				atTop = true
				if m.AnswersNow != nil && !*m.AnswersNow {
					t.Errorf("Stifle at the trigger on top: answers_now false, want it kept")
				}
			}
			if paramsName(m, spell) {
				t.Errorf("Stifle is offered at a spell")
			}
		}
		if !atTop {
			t.Fatalf("Stifle is not offered at the trigger on top: %v", labels(moves))
		}
	})
	t.Run("under the seat's own trigger, this rule leaves the verdict", func(t *testing.T) {
		b := board(t)
		cs := handCard(b.seat, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: oracleCounterspell})
		spell := pushSpellAW(b.g, b.active, divination)
		harmless(b, b.seat)
		givePriority(b.g, b.seat)
		if got, ok := counterVerdictAt(t, b.g, b.seat, cs, spell); !ok || got != "absent" {
			t.Errorf("Counterspell at Divination under your own trigger: answers_now %s (offered %v), want absent (#7859 passes it in the readers)", got, ok)
		}
	})
}
