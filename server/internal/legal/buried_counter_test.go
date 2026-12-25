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
	t.Run("under the seat's own trigger, the counter waits (#7992)", func(t *testing.T) {
		b := board(t)
		cs := handCard(b.seat, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: oracleCounterspell})
		spell := pushSpellAW(b.g, b.active, divination)
		harmless(b, b.seat)
		givePriority(b.g, b.seat)
		if got, ok := counterVerdictAt(t, b.g, b.seat, cs, spell); !ok || got != "false" {
			t.Errorf("Counterspell at Divination under your own trigger: answers_now %s (offered %v), want false", got, ok)
		}
	})
}

// TestAnswersNowOwnItemOnTopOfAnOpponents is #7992 (the owner's decision of
// 2026-12-24, with Ian's caveat): with the seat's own spell or activated
// ability on top of an opponent's spell, a move aimed only at that spell
// waits until it is on top. A follow-up the seat could put on top of its own
// now (Lightning Bolt at a creature) keeps its verdict, and so its stop.
func TestAnswersNowOwnItemOnTopOfAnOpponents(t *testing.T) {
	divination := game.Card{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}"}
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
	swords := game.Card{Name: "Swords to Plowshares", TypeLine: "Instant", ManaCost: "{W}"}
	for _, tc := range []struct {
		name    string
		mine    func(b *kindBoard)
		between bool
		cs, bt  string
	}{
		{"your spell on top", func(b *kindBoard) {
			pushSpellAW(b.g, b.seat, swords, game.TargetRef{Kind: game.TargetCard, ID: b.otherBear})
		}, false, "false", "absent"},
		{"your activated ability on top", func(b *kindBoard) {
			src := battlefieldCard(b.g, b.seat, game.Card{Name: "Your Source", TypeLine: "Artifact"})
			pushAbilityAW(b.g, b.seat, src, game.StackItemActivated, "your ability", nil)
		}, false, "false", "absent"},
		{"your spell on top of a threat of theirs on top of their spell", func(b *kindBoard) {
			pushSpellAW(b.g, b.seat, swords, game.TargetRef{Kind: game.TargetCard, ID: b.otherBear})
		}, true, "absent", "absent"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			advanceTo(t, b.g, game.StepPrecombatMain)
			lands(b.g, b.seat, "Island", "Island", 2)
			lands(b.g, b.seat, "Mountain", "Mountain", 1)
			cs := handCard(b.seat, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: oracleCounterspell})
			bolt := handCard(b.seat, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleLightningBolt})
			spell := pushSpellAW(b.g, b.active, divination)
			if tc.between {
				pushSpellAW(b.g, b.active, murder, game.TargetRef{Kind: game.TargetCard, ID: b.bear})
			}
			tc.mine(b)
			givePriority(b.g, b.seat)
			if got, ok := counterVerdictAt(t, b.g, b.seat, cs, spell); !ok || got != tc.cs {
				t.Errorf("Counterspell at their Divination: answers_now %s (offered %v), want %s", got, ok, tc.cs)
			}
			if got, ok := counterVerdictAt(t, b.g, b.seat, bolt, b.otherBear); !ok || got != tc.bt {
				t.Errorf("Lightning Bolt at their creature: answers_now %s (offered %v), want %s", got, ok, tc.bt)
			}
		})
	}
}
