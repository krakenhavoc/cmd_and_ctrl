package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_uncounterable_test.go — #7787. A counter whose every
// target can't be countered held smart auto-pass: Counterspell and An Offer
// You Can't Refuse stopped their holder under an opponent's Supreme
// Verdict, and Dispel under Void Rend. The counter resolves and does
// nothing.

const (
	oracleSupremeVerdict = "0230de18-8d15-4cfa-9d42-7ccddd9f9570"
	oracleUnsubstantiate = "c387f46f-ad91-4964-8dc6-acefe537fe3c"
	oracleSerpopard      = "4bdfd718-f474-4223-88d8-7fa9fb0c86b4"
	oracleFlareOfDenial  = "437cfd16-94bc-43ba-afd8-e9e9d028a4ca"
	oracleFlusterstorm   = "86bf58f2-7f25-4e10-b797-25e0e8e67769"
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

// TestAnswersNowCounterOnceTheSpellIsCounterable: an opponent's creature
// spell under their Prowling Serpopard holds no counter. When a Murder on
// the stack above it destroys the Serpopard, the seat has priority again
// before the creature resolves, and the counter keeps its class then.
func TestAnswersNowCounterOnceTheSpellIsCounterable(t *testing.T) {
	for offset := 1; offset < 4; offset++ {
		g := newTable(t)
		for _, p := range g.Seats {
			clearHand(p)
		}
		opp := g.Seats[g.Turn.ActiveSeat]
		me := g.Seats[(g.Turn.ActiveSeat+offset)%4]
		other := g.Seats[(g.Turn.ActiveSeat+offset%3+1)%4]
		advanceTo(t, g, game.StepPrecombatMain)
		cs := counterspellAndIslands(g, me)
		serpopard := battlefieldCard(g, opp, game.Card{Name: "Prowling Serpopard", TypeLine: "Creature — Cat Snake", ManaCost: "{1}{G}{G}", Power: 4, Toughness: 3, OracleID: oracleSerpopard})
		bears := pushSpellAW(g, opp, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
		if got := ownStackVerdict(t, g, me, cs, legal.KindCast, bears); got != "false" {
			t.Errorf("seat +%d: Counterspell at a creature spell Prowling Serpopard covers: answers_now %s, want false", offset, got)
		}
		pushSpellAW(g, other, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder},
			game.TargetRef{Kind: game.TargetCard, ID: serpopard})
		givePriority(g, other)
		passUntilOnStack(t, g, me, 1)
		if got := verdictString(moveNaming(t, g, me.ID, cs, legal.KindCast, bears).AnswersNow); got != "absent" {
			t.Errorf("seat +%d: Counterspell once Murder destroyed the Serpopard: answers_now %s, want absent", offset, got)
		}
	}
}

// TestAnswersNowCounterWhosePaymentAnswers: Flare of Denial cast for mana
// at a Supreme Verdict answers nothing, but sacrificing a creature the
// Verdict would destroy is an outlet (ADR 0142's owner answer 4), so that
// payment keeps its class. Under a spell that threatens nothing it doesn't.
func TestAnswersNowCounterWhosePaymentAnswers(t *testing.T) {
	flareVerdicts := func(t *testing.T, g *game.Game, me *game.Player, target uuid.UUID) (mana, sac string) {
		t.Helper()
		flare := handCard(me, game.Card{Name: "Flare of Denial", TypeLine: "Instant", ManaCost: "{1}{U}{U}", OracleID: oracleFlareOfDenial})
		fish := battlefieldCard(g, me, game.Card{Name: "Blue Fish", TypeLine: "Creature — Fish", ManaCost: "{U}", Colors: []string{"U"}, Power: 1, Toughness: 1})
		givePriority(g, me)
		for _, m := range movesFrom(legal.EnumerateFor(g, me.ID), flare, legal.KindCast) {
			switch {
			case !paramsName(m, target):
			case paramsName(m, fish):
				sac = verdictString(m.AnswersNow)
			default:
				mana = verdictString(m.AnswersNow)
			}
		}
		return mana, sac
	}
	g, me, _, _, _, verdict := uncounterableBoard(t)
	if mana, sac := flareVerdicts(t, g, me, verdict); mana != "false" || sac != "absent" {
		t.Errorf("Flare of Denial at Supreme Verdict: answers_now %q for mana, %q for a creature; want false, absent", mana, sac)
	}
	g, me, opp, _, _, verdict := uncounterableBoard(t)
	g.WithWriteLock(func() {
		delete(g.StackMeta, verdict)
		g.Stack.Cards = nil
	})
	div := pushSpellAW(g, opp, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	markUncounterable(g, div)
	if mana, sac := flareVerdicts(t, g, me, div); mana != "false" || sac != "false" {
		t.Errorf("Flare of Denial at an uncounterable Grizzly Bears: answers_now %q for mana, %q for a creature; want false, false", mana, sac)
	}
}

// TestAnswersNowUndeclaredCountersAtAnUncounterableSpell: a storm counter,
// whose copies may choose new targets, and a modal one keep their class.
func TestAnswersNowUndeclaredCountersAtAnUncounterableSpell(t *testing.T) {
	g, me, _, _, _, verdict := uncounterableBoard(t)
	lands(g, me, "Island", "Island", 2)
	for _, c := range []game.Card{
		{Name: "Flusterstorm", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleFlusterstorm},
		{Name: "Mystic Confluence", TypeLine: "Instant", ManaCost: "{3}{U}{U}{U}", OracleID: oracleMysticConfluenceVO},
	} {
		if got := ownStackVerdict(t, g, me, handCard(me, c), legal.KindCast, verdict); got == "false" {
			t.Errorf("%s at an opponent's Supreme Verdict: answers_now false, want it kept", c.Name)
		}
	}
}
