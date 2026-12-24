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
//
// #7812 narrowed the targeted case: the seat chose its trigger's targets
// itself as the trigger went on the stack (CR 603.3d), so while every one
// is still legal a redirect only picks again. Falkenrath Noble's drain at
// a live opponent held 8 idle stops in 64 games (seed 7991001, turns 8
// and 9). A target that is no longer legal (CR 608.2b), a drained player
// who has lost or a creature that has left the battlefield, still
// matches: moving it saves the trigger.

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

func TestAnswersNowRedirectAtOwnTriggerWithALegalTargetKeepsItsVerdict(t *testing.T) {
	g, me, swat, trig := swatBoard(t, true)
	m := moveNaming(t, g, me.ID, swat, legal.KindCast, trig)
	if verdictString(m.AnswersNow) == "true" {
		t.Errorf("Deflecting Swat at your own trigger aimed at a live opponent you just chose: answers_now true, want its own verdict (%s)", m.Label)
	}
}

func TestAnswersNowRedirectAtOwnTriggerWhosePlayerLostAnswersIt(t *testing.T) {
	g, me, swat, trig := swatBoard(t, true)
	g.WithWriteLock(func() {
		drained := g.StackMeta[trig].Targets[0].ID
		for _, p := range g.Seats {
			if p.ID == drained {
				p.Eliminated = true
			}
		}
	})
	m := moveNaming(t, g, me.ID, swat, legal.KindCast, trig)
	if verdictString(m.AnswersNow) != "true" {
		t.Errorf("Deflecting Swat at your own trigger whose target player has lost: answers_now %s, want true (%s)", verdictString(m.AnswersNow), m.Label)
	}
}

const oracleBristlyBillRT = "d3b2d8a2-d3bc-448c-9cf6-6bead6010c28"

// billBoard is swatBoard with Bristly Bill's trigger ("put a +1/+1
// counter on target creature") on top, aimed at an opponent's creature
// token.
func billBoard(t *testing.T) (g *game.Game, me *game.Player, swat, trig, token uuid.UUID) {
	t.Helper()
	g, me, opp := ownTopBoard(t, game.StepUpkeep)
	billCard := game.Card{Name: "Bristly Bill, Spine Sower", TypeLine: "Legendary Creature — Plant Druid", OracleID: oracleBristlyBillRT}
	bill := battlefieldCard(g, me, billCard)
	token = battlefieldCard(g, opp, game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1})
	swat = handCard(me, game.Card{Name: "Deflecting Swat", TypeLine: "Instant", ManaCost: "{2}{R}", OracleID: oracleDeflectingSwatRT})
	lands(g, me, "Mountain", "Mountain", 3)
	ref, key := triggerRefAW(t, billCard, "+1/+1 counter on target creature")
	trig = pushAbilityAW(g, me, bill, game.StackItemTriggered, key, ref, game.TargetRef{Kind: game.TargetCard, ID: token})
	givePriority(g, me)
	return g, me, swat, trig, token
}

func TestAnswersNowRedirectAtOwnTriggerAimedAtALiveCreatureKeepsItsVerdict(t *testing.T) {
	g, me, swat, trig, _ := billBoard(t)
	m := moveNaming(t, g, me.ID, swat, legal.KindCast, trig)
	if verdictString(m.AnswersNow) == "true" {
		t.Errorf("Deflecting Swat at your own Bristly Bill trigger aimed at a creature still on the battlefield: answers_now true, want its own verdict (%s)", m.Label)
	}
}

// The token died in response and ceased to exist (CR 111.7), so the
// trigger would do nothing (CR 608.2b) unless it gets a new target.
func TestAnswersNowRedirectAtOwnTriggerWhoseCreatureIsGoneAnswersIt(t *testing.T) {
	g, me, swat, trig, token := billBoard(t)
	g.WithWriteLock(func() {
		if _, err := g.Battlefield.Remove(token); err != nil {
			t.Fatal(err)
		}
	})
	m := moveNaming(t, g, me.ID, swat, legal.KindCast, trig)
	if verdictString(m.AnswersNow) != "true" {
		t.Errorf("Deflecting Swat at your own trigger whose target token is gone: answers_now %s, want true (%s)", verdictString(m.AnswersNow), m.Label)
	}
}
