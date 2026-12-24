package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_uncounterable_test.go — #7787. A counter whose every
// target can't be countered held smart auto-pass: pass34 saw Counterspell
// and An Offer You Can't Refuse stop their holder under an opponent's
// Supreme Verdict (table T2, turn 5), Dispel under Void Rend, and Force of
// Negation under Supreme Verdict. The counter resolves and does nothing.

const (
	oracleSupremeVerdict = "0230de18-8d15-4cfa-9d42-7ccddd9f9570"
	oracleUnsubstantiate = "c387f46f-ad91-4964-8dc6-acefe537fe3c"
)

// uncounterableBoard is an opponent's precombat main phase with the seat
// holding priority, Counterspell and Unsubstantiate in hand, four Islands, and
// the opponent's Supreme Verdict on the stack.
func uncounterableBoard(t *testing.T) (g *game.Game, me, opp *game.Player, cs, unsub, verdict uuid.UUID) {
	t.Helper()
	g = newTable(t)
	for _, p := range g.Seats {
		clearHand(p)
	}
	opp = g.Seats[g.Turn.ActiveSeat]
	me = g.Seats[(g.Turn.ActiveSeat+1)%4]
	advanceTo(t, g, game.StepPrecombatMain)
	lands(g, me, "Island", "Island", 4)
	cs = handCard(me, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: oracleCounterspell})
	unsub = handCard(me, game.Card{Name: "Unsubstantiate", TypeLine: "Instant", ManaCost: "{1}{U}", OracleID: oracleUnsubstantiate})
	verdict = pushSpellAW(g, opp, game.Card{Name: "Supreme Verdict", TypeLine: "Sorcery", ManaCost: "{1}{W}{W}{U}", OracleID: oracleSupremeVerdict})
	return g, me, opp, cs, unsub, verdict
}

func markUncounterable(g *game.Game, id uuid.UUID) {
	g.WithWriteLock(func() {
		g.StackMeta[id].CantBeCountered = []game.CounterShieldMark{{}}
	})
}

func TestAnswersNowCounterAtAnUncounterableSpell(t *testing.T) {
	g, me, _, cs, _, verdict := uncounterableBoard(t)
	if got := ownStackVerdict(t, g, me, cs, legal.KindCast, verdict); got != "false" {
		t.Errorf("Counterspell at an opponent's Supreme Verdict: answers_now %s, want false", got)
	}
}

// TestAnswersNowNonCounterAtAnUncounterableSpell: Unsubstantiate returns
// the spell, and declares no Counters, so it keeps its class (remove: no
// verdict, Q1).
func TestAnswersNowNonCounterAtAnUncounterableSpell(t *testing.T) {
	g, me, _, _, unsub, verdict := uncounterableBoard(t)
	if got := ownStackVerdict(t, g, me, unsub, legal.KindCast, verdict); got != "absent" {
		t.Errorf("Unsubstantiate at an opponent's Supreme Verdict: answers_now %s, want absent", got)
	}
}

// TestAnswersNowCounterAtACounterableSpell: a spell that can be countered
// keeps the counter's class, beside an uncounterable one.
func TestAnswersNowCounterAtACounterableSpell(t *testing.T) {
	g, me, opp, cs, _, verdict := uncounterableBoard(t)
	bears := pushSpellAW(g, opp, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	if got := ownStackVerdict(t, g, me, cs, legal.KindCast, bears); got != "absent" {
		t.Errorf("Counterspell at an opponent's Grizzly Bears: answers_now %s, want absent", got)
	}
	if got := ownStackVerdict(t, g, me, cs, legal.KindCast, verdict); got != "false" {
		t.Errorf("Counterspell at Supreme Verdict under Grizzly Bears: answers_now %s, want false", got)
	}
}

// TestAnswersNowCounterAtAMarkedSpell: a spell made uncounterable by a
// mark on its stack item (a mana rider, a granted shield) reads the same.
func TestAnswersNowCounterAtAMarkedSpell(t *testing.T) {
	g, me, opp, cs, _, _ := uncounterableBoard(t)
	bears := pushSpellAW(g, opp, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	markUncounterable(g, bears)
	if got := ownStackVerdict(t, g, me, cs, legal.KindCast, bears); got != "false" {
		t.Errorf("Counterspell at an uncounterable Grizzly Bears: answers_now %s, want false", got)
	}
}
