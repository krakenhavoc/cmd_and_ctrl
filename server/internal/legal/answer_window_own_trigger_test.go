package legal_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_own_trigger_test.go — #6523. A move aimed at the seat's
// own triggered ability on top of the stack (Strionic Resonator copying
// it) answers it now: answers_now true, which the client's own-stack
// auto-pass holds for. The seat's own spell on top, or an opponent's
// item on top, leaves the move's verdict as it was.

const oracleStrionicResonatorOT = "cf751552-156f-4f81-ac94-9814dce099f9"

// ownTriggerBoard is the active seat with an untapped Strionic Resonator
// and two Islands to pay for it, in its precombat main phase.
func ownTriggerBoard(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := newTable(t)
	for _, p := range g.Seats {
		clearHand(p)
	}
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	advanceTo(t, g, game.StepPrecombatMain)
	res := battlefieldCard(g, me, game.Card{Name: "Strionic Resonator", TypeLine: "Artifact", OracleID: oracleStrionicResonatorOT})
	lands(g, me, "Island", "Island", 2)
	givePriority(g, me)
	return g, me, opp, res
}

// resonatorMoveAt is the Resonator activation that targets `item`.
func resonatorMoveAt(t *testing.T, g *game.Game, seat, res, item uuid.UUID) legal.Move {
	t.Helper()
	moves := legal.EnumerateFor(g, seat)
	for _, m := range movesFrom(moves, res, legal.KindActivate) {
		if m.TargetsStack && paramsName(m, item) {
			return m
		}
	}
	t.Fatalf("no Strionic Resonator move targets %s: %v", item, labels(moves))
	return legal.Move{}
}

// paramsName reports whether the move's params name `id`.
func paramsName(m legal.Move, id uuid.UUID) bool {
	return strings.Contains(string(m.Params), id.String())
}

func TestAnswersNowOwnTriggerOnTopIsAnsweredByACopy(t *testing.T) {
	g, me, _, res := ownTriggerBoard(t)
	src := battlefieldCard(g, me, game.Card{Name: "Trigger Source", TypeLine: "Artifact"})
	trig := pushAbilityAW(g, me, src, game.StackItemTriggered, "your trigger", nil)

	m := resonatorMoveAt(t, g, me.ID, res, trig)
	if verdictString(m.AnswersNow) != "true" {
		t.Errorf("copying your own trigger on top of the stack: answers_now %s, want true (%s)", verdictString(m.AnswersNow), m.Label)
	}
}

func TestAnswersNowOwnSpellOnTopKeepsTheVerdict(t *testing.T) {
	g, me, _, res := ownTriggerBoard(t)
	src := battlefieldCard(g, me, game.Card{Name: "Trigger Source", TypeLine: "Artifact"})
	trig := pushAbilityAW(g, me, src, game.StackItemTriggered, "your trigger", nil)
	pushSpellAW(g, me, game.Card{Name: "Your Spell", TypeLine: "Instant", ManaCost: "{U}"})

	m := resonatorMoveAt(t, g, me.ID, res, trig)
	if m.AnswersNow != nil {
		t.Errorf("your own spell on top: answers_now %s, want absent (%s)", verdictString(m.AnswersNow), m.Label)
	}
}

func TestAnswersNowOpponentItemOnTopKeepsTheVerdict(t *testing.T) {
	g, me, opp, res := ownTriggerBoard(t)
	src := battlefieldCard(g, me, game.Card{Name: "Trigger Source", TypeLine: "Artifact"})
	theirs := battlefieldCard(g, opp, game.Card{Name: "Their Source", TypeLine: "Artifact"})
	trig := pushAbilityAW(g, me, src, game.StackItemTriggered, "your trigger", nil)
	pushAbilityAW(g, opp, theirs, game.StackItemTriggered, "their trigger", nil)

	m := resonatorMoveAt(t, g, me.ID, res, trig)
	if m.AnswersNow != nil {
		t.Errorf("an opponent's trigger on top: answers_now %s, want absent (%s)", verdictString(m.AnswersNow), m.Label)
	}
	if !m.TargetsStack {
		t.Error("the Resonator move still targets the stack, so it is still a counter-class response")
	}
}
