package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_buried_threat_test.go is ADR 0009's amendment of
// 2026-12-22 (#7173): an opponent's threat stops the seat once, when it is
// on top of the stack, not again under each harmless trigger an opponent
// has above it.

func TestAnswersNowThreatUnderHarmlessItems(t *testing.T) {
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder}
	wrath := game.Card{Name: "Wrath of God", TypeLine: "Sorcery", ManaCost: "{2}{W}{W}", OracleID: oracleWrathOfGodAW}
	at := func(id uuid.UUID) game.TargetRef { return game.TargetRef{Kind: game.TargetCard, ID: id} }

	setup := func(t *testing.T) *kindBoard {
		b := newKindBoard(t, 1, false)
		advanceTo(t, b.g, game.StepPrecombatMain)
		return b
	}
	// trigger puts a triggered ability of `by`'s on top of the stack.
	trigger := func(b *kindBoard, by *game.Player, targets ...game.TargetRef) uuid.UUID {
		src := battlefieldCard(b.g, by, creature("Cast Trigger Source", "{R}", 1, 1))
		return pushAbilityAW(b.g, by, src, game.StackItemTriggered, "Cast Trigger Source — whenever a player casts a spell", nil, targets...)
	}
	check := func(t *testing.T, b *kindBoard, want game.Answers) {
		t.Helper()
		givePriority(b.g, b.seat)
		b.check(t, want)
	}
	// resolve takes an ability off the stack, as resolving it would.
	resolve := func(b *kindBoard, ids ...uuid.UUID) {
		b.g.WithWriteLock(func() {
			for _, id := range ids {
				delete(b.g.StackMeta, id)
			}
		})
	}

	t.Run("a removal spell under two triggers stops once, on top", func(t *testing.T) {
		b := setup(t)
		pushSpellAW(b.g, b.active, murder, at(b.bear))
		first := trigger(b, b.active)
		second := trigger(b, b.other)
		check(t, b, onSpell)
		resolve(b, second)
		check(t, b, onSpell)
		resolve(b, first)
		check(t, b, saving|onSpell)
	})
	t.Run("a wipe under a trigger", func(t *testing.T) {
		b := setup(t)
		pushSpellAW(b.g, b.active, wrath)
		h := trigger(b, b.other)
		check(t, b, onSpell)
		resolve(b, h)
		check(t, b, saving|onSpell)
	})
	t.Run("a trigger under the threat hides nothing", func(t *testing.T) {
		b := setup(t)
		trigger(b, b.other)
		pushSpellAW(b.g, b.active, murder, at(b.bear))
		check(t, b, saving|onSpell)
	})
	t.Run("a new threat above the harmless trigger still stops", func(t *testing.T) {
		b := setup(t)
		pushSpellAW(b.g, b.active, murder, at(b.bear))
		trigger(b, b.active)
		trigger(b, b.other, at(b.bear))
		check(t, b, saving|onSpell)
	})
	t.Run("a threat right above another hides neither", func(t *testing.T) {
		b := setup(t)
		pushSpellAW(b.g, b.active, wrath)
		trigger(b, b.other, game.TargetRef{Kind: game.TargetPlayer, ID: b.seat.ID})
		check(t, b, saving|onSpell)
	})
	t.Run("the seat's own trigger hides nothing", func(t *testing.T) {
		b := setup(t)
		pushSpellAW(b.g, b.active, murder, at(b.bear))
		trigger(b, b.seat)
		check(t, b, saving|onSpell)
	})
	t.Run("a threat whose target changed under the trigger is read as it is on top", func(t *testing.T) {
		b := setup(t)
		spell := pushSpellAW(b.g, b.active, murder, at(b.otherBear))
		h := trigger(b, b.active)
		check(t, b, onSpell)
		b.g.WithWriteLock(func() { b.g.StackMeta[spell].Targets = []game.TargetRef{at(b.bear)} })
		resolve(b, h)
		check(t, b, saving|onSpell)
	})
	t.Run("a targeted creature's own sacrifice row waits too", func(t *testing.T) {
		b := setup(t)
		c := creature("Self Sacrificer", "{G}", 1, 1)
		c.ActivatedAbilities = []game.ActivatedAbilityShape{{
			Label:   "Sacrifice this creature: something",
			Purpose: game.Purpose{Answers: game.AnswerRestrict},
			Cost:    game.AbilityCost{SacrificeSelf: true},
			Effect:  func(*game.Game, *game.StackItem) error { return nil },
		}}
		id := battlefieldCard(b.g, b.seat, c)
		src := battlefieldCard(b.g, b.active, creature("Aimed Source", "{R}", 1, 1))
		pushAbilityAW(b.g, b.active, src, game.StackItemTriggered, "Aimed Source — damage", nil, at(id))
		h := trigger(b, b.other)
		givePriority(b.g, b.seat)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Self Sacrificer", id, legal.KindActivate, verdict(false))
		resolve(b, h)
		wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Self Sacrificer", id, legal.KindActivate, verdict(true))
	})
}
