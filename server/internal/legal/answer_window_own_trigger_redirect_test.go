package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_own_trigger_redirect_test.go — #7373, ADR 0009's
// amendment of 2026-12-23. Deflecting Swat's only target slot declares
// Redirects (#6764): it changes the targets of the spell or ability it
// picks (CR 115.7). Aimed at the seat's own trigger on top of the stack,
// it changes nothing when that trigger has no targets, so #6523's match
// no longer holds it there (78 idle stops in passaudit13's 108 games). A
// trigger with a target, which a redirect can move, still matches.

// swatBoard is the active seat in its precombat main phase with
// Deflecting Swat in hand, three Mountains to cast it, and a source for
// its own trigger.
func swatBoard(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g, me, opp := ownTopBoard(t, game.StepPrecombatMain)
	swat := handCard(me, game.Card{Name: "Deflecting Swat", TypeLine: "Instant", ManaCost: "{2}{R}", OracleID: effectstest.DeflectingSwatOracle})
	lands(g, me, "Mountain", "Mountain", 3)
	src := battlefieldCard(g, me, game.Card{Name: "Trigger Source", TypeLine: "Artifact"})
	givePriority(g, me)
	return g, me, opp, swat, src
}

func TestAnswersNowARedirectAtYourUntargetedTriggerKeepsTheVerdict(t *testing.T) {
	g, me, _, swat, src := swatBoard(t)
	trig := pushAbilityAW(g, me, src, game.StackItemTriggered, "Trigger Source — each opponent loses 1 life", nil)

	m := moveNaming(t, g, me.ID, swat, legal.KindCast, trig)
	if verdictString(m.AnswersNow) == "true" {
		t.Errorf("Deflecting Swat at your own trigger with no targets: answers_now true, want the move's own verdict (%s)", m.Label)
	}
}

func TestAnswersNowARedirectAtYourTargetedTriggerAnswersIt(t *testing.T) {
	g, me, opp, swat, src := swatBoard(t)
	victim := battlefieldCard(g, opp, game.Card{Name: "Their Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	trig := pushAbilityAW(g, me, src, game.StackItemTriggered, "Trigger Source — 1 damage to target creature", nil,
		game.TargetRef{Kind: game.TargetCard, ID: victim})

	m := moveNaming(t, g, me.ID, swat, legal.KindCast, trig)
	if verdictString(m.AnswersNow) != "true" {
		t.Errorf("Deflecting Swat at your own trigger with a target: answers_now %s, want true (%s)", verdictString(m.AnswersNow), m.Label)
	}
}
