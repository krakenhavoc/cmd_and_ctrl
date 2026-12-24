package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_own_counter_test.go — #7805. A second counter at a spell
// the seat's own counter already targets held smart auto-pass: pass34 saw
// An Offer You Can't Refuse and Spell Pierce stop their holder at an
// opponent's Despark under the holder's own Dovin's Veto (table T0,
// turn 9). The seat's counter resolves first, and an answer to it lands
// on top, where the seat stops.

const oracleNegate = "3407fe41-fdd3-4119-8f70-4bc4590a379f"

// ownCounterBoard is an opponent's precombat main phase with the seat
// holding priority, Negate in hand, four Islands, the opponent's Despark
// on the stack and the seat's own Counterspell above it, targeting it.
func ownCounterBoard(t *testing.T) (g *game.Game, me, opp *game.Player, negate, despark, cs uuid.UUID) {
	t.Helper()
	g = newTable(t)
	for _, p := range g.Seats {
		clearHand(p)
	}
	opp = g.Seats[g.Turn.ActiveSeat]
	me = g.Seats[(g.Turn.ActiveSeat+1)%4]
	advanceTo(t, g, game.StepPrecombatMain)
	lands(g, me, "Island", "Island", 4)
	negate = handCard(me, game.Card{Name: "Negate", TypeLine: "Instant", ManaCost: "{1}{U}", OracleID: oracleNegate})
	despark = pushSpellAW(g, opp, game.Card{Name: "Despark", TypeLine: "Instant", ManaCost: "{W}{B}"})
	cs = pushSpellAW(g, me, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: oracleCounterspell},
		game.TargetRef{Kind: game.TargetCard, ID: despark})
	return g, me, opp, negate, despark, cs
}

func TestAnswersNowSecondCounterAtASpellYourCounterTargets(t *testing.T) {
	g, me, _, negate, despark, _ := ownCounterBoard(t)
	if got := ownStackVerdict(t, g, me, negate, legal.KindCast, despark); got != "false" {
		t.Errorf("Negate at a Despark your Counterspell targets: answers_now %s, want false", got)
	}
}

// TestAnswersNowSecondCounterWhenYourCounterIsAnswered: an opponent's
// Counterspell at the seat's Counterspell makes the backup a real answer,
// so it keeps its class (remove: no verdict, Q1).
func TestAnswersNowSecondCounterWhenYourCounterIsAnswered(t *testing.T) {
	g, me, opp, negate, despark, cs := ownCounterBoard(t)
	theirs := pushSpellAW(g, opp, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: oracleCounterspell},
		game.TargetRef{Kind: game.TargetCard, ID: cs})
	if got := ownStackVerdict(t, g, me, negate, legal.KindCast, despark); got != "absent" {
		t.Errorf("Negate at Despark while an opponent counters your Counterspell: answers_now %s, want absent", got)
	}
	if got := ownStackVerdict(t, g, me, negate, legal.KindCast, theirs); got != "absent" {
		t.Errorf("Negate at the opponent's Counterspell: answers_now %s, want absent", got)
	}
}

// TestAnswersNowCounterBesideYourUnsubstantiate: Unsubstantiate declares
// no Counters (it returns the spell to its owner's hand, which a spell
// that can't be countered doesn't stop), so a counter at the spell it
// targets keeps its class.
func TestAnswersNowCounterBesideYourUnsubstantiate(t *testing.T) {
	gm, me, _, negate, despark, cs := ownCounterBoard(t)
	gm.WithWriteLock(func() {
		for i := range gm.Stack.Cards {
			if gm.Stack.Cards[i].InstanceID == cs {
				gm.Stack.Cards[i].Name, gm.Stack.Cards[i].OracleID = "Unsubstantiate", oracleUnsubstantiate
			}
		}
	})
	if got := ownStackVerdict(t, gm, me, negate, legal.KindCast, despark); got != "absent" {
		t.Errorf("Negate at a Despark your Unsubstantiate targets: answers_now %s, want absent", got)
	}
}
