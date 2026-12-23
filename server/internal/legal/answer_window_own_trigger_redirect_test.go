package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_own_trigger_redirect_test.go — #7373. A redirect
// ("you may choose new targets for target spell or ability", Deflecting
// Swat) aimed at the seat's own trigger on top of the stack answers it
// only when the trigger has a target to move (CR 115.7). Reckless
// Fireweaver's "1 damage to each opponent" and Psychosis Crawler's "each
// opponent loses 1 life" have none: redirecting them changes nothing, so
// the move keeps its own verdict instead of #6523's match (seed 440201
// turn 9; Deflecting Swat held 78 idle stops on own-only stacks in 108
// games). A trigger with a target still matches, and so does a copy.

const oracleDeflectingSwatRT = "ae120613-97d6-4393-b39d-c3e6c076f5d6"

// swatBoard is the active seat in its upkeep with Deflecting Swat in
// hand and three Mountains to pay for it, and its own trigger on top of
// the stack, aimed at an opponent when targetsOpp is set.
func swatBoard(t *testing.T, targetsOpp bool) (g *game.Game, me *game.Player, swat, trig uuid.UUID) {
	t.Helper()
	g, me, opp := ownTopBoard(t, game.StepUpkeep)
	var targets []game.TargetRef
	if targetsOpp {
		targets = append(targets, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID})
	}
	src := battlefieldCard(g, me, game.Card{Name: "Trigger Source", TypeLine: "Artifact"})
	swat = handCard(me, game.Card{Name: "Deflecting Swat", TypeLine: "Instant", ManaCost: "{2}{R}", OracleID: oracleDeflectingSwatRT})
	lands(g, me, "Mountain", "Mountain", 3)
	trig = pushAbilityAW(g, me, src, game.StackItemTriggered, "your trigger", nil, targets...)
	givePriority(g, me)
	return g, me, swat, trig
}

func TestAnswersNowRedirectAtOwnUntargetedTriggerKeepsItsVerdict(t *testing.T) {
	g, me, swat, trig := swatBoard(t, false)
	m := moveNaming(t, g, me.ID, swat, legal.KindCast, trig)
	if verdictString(m.AnswersNow) == "true" {
		t.Errorf("Deflecting Swat at your own trigger with no target: answers_now true, want its own verdict (%s)", m.Label)
	}
}

func TestAnswersNowRedirectAtOwnTargetedTriggerAnswersIt(t *testing.T) {
	g, me, swat, trig := swatBoard(t, true)
	m := moveNaming(t, g, me.ID, swat, legal.KindCast, trig)
	if verdictString(m.AnswersNow) != "true" {
		t.Errorf("Deflecting Swat at your own trigger that targets a player: answers_now %s, want true (%s)", verdictString(m.AnswersNow), m.Label)
	}
}
