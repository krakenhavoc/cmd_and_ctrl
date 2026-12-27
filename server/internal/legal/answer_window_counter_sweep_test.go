package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_counter_sweep_test.go — #7806. The catalog's plain
// counterspells declare TargetPurpose.Counters, so #7787 reaches them: Mana
// Leak at an opponent's Supreme Verdict holds no stop. Quash keeps its
// stop: its search exiles the spell's namesakes whether or not the spell
// can be countered, so it is left undeclared. So does Absorb: its 3 life
// can be the difference under an uncounterable burn spell.

const (
	oracleManaLeak = "c61fe162-2202-4e56-9ba0-393547f9875f"
	oracleQuash    = "255131a2-616c-4c8d-a36a-14e5b5ab345e"

	oracleAbsorb         = "132ca99a-a3c7-4ed6-b4d0-0edcd7140ca2"
	oracleFamiliarsRuse  = "3b6d773b-e2f7-4e74-9e77-f2e0d369a31e"
	oracleDoubleNegative = "9fe57d74-0394-4263-a1b1-da9773b485a6"
	oracleVoidslime      = "c4851768-e210-4aaf-935e-715942e198f9"
	oracleSpiderPunk     = "03bf7a90-78c1-4e83-8553-e22d85e49876"
)

func TestAnswersNowDeclaredCounterAtAnUncounterableSpell(t *testing.T) {
	g, me, _, _, _, verdict := uncounterableBoard(t)
	leak := handCard(me, game.Card{Name: "Mana Leak", TypeLine: "Instant", ManaCost: "{1}{U}", OracleID: oracleManaLeak})
	if got := ownStackVerdict(t, g, me, leak, legal.KindCast, verdict); got != "false" {
		t.Errorf("Mana Leak at an opponent's Supreme Verdict: answers_now %s, want false", got)
	}
	quash := handCard(me, game.Card{Name: "Quash", TypeLine: "Instant", ManaCost: "{2}{U}{U}", OracleID: oracleQuash})
	if got := ownStackVerdict(t, g, me, quash, legal.KindCast, verdict); got != "absent" {
		t.Errorf("Quash at an opponent's Supreme Verdict: answers_now %s, want absent", got)
	}
	absorb := handCard(me, game.Card{Name: "Absorb", TypeLine: "Instant", ManaCost: "{W}{U}{U}", OracleID: oracleAbsorb})
	lands(g, me, "Plains", "Plains", 1)
	if got := ownStackVerdict(t, g, me, absorb, legal.KindCast, verdict); got != "absent" {
		t.Errorf("Absorb at an opponent's Supreme Verdict: answers_now %s, want absent", got)
	}
}

// TestAnswersNowCounterWhoseCostSavesACreature: Familiar's Ruse returns a
// creature to hand as it is cast, which saves it from a Supreme Verdict
// whatever the counter does. Under a spell that threatens nothing it
// answers nothing.
func TestAnswersNowCounterWhoseCostSavesACreature(t *testing.T) {
	g, me, opp, _, _, verdict := uncounterableBoard(t)
	battlefieldCard(g, me, creature("Seat Bear", "{1}{G}", 2, 2))
	ruse := handCard(me, game.Card{Name: "Familiar's Ruse", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: oracleFamiliarsRuse})
	if got := ownStackVerdict(t, g, me, ruse, legal.KindCast, verdict); got != "absent" {
		t.Errorf("Familiar's Ruse at Supreme Verdict: answers_now %s, want absent", got)
	}
	g.WithWriteLock(func() {
		delete(g.StackMeta, verdict)
		g.Stack.Cards = nil
	})
	bears := pushSpellAW(g, opp, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	markUncounterable(g, bears)
	if got := ownStackVerdict(t, g, me, ruse, legal.KindCast, bears); got != "false" {
		t.Errorf("Familiar's Ruse at an uncounterable Grizzly Bears: answers_now %s, want false", got)
	}
}

// TestAnswersNowCounterWithTwoTargets: Double Negative at Supreme Verdict
// and at a spell that can be countered keeps its class; at the Verdict
// alone it answers nothing.
func TestAnswersNowCounterWithTwoTargets(t *testing.T) {
	g := newTable(t)
	for _, p := range g.Seats {
		clearHand(p)
	}
	opp := g.Seats[g.Turn.ActiveSeat]
	me := g.Seats[(g.Turn.ActiveSeat+1)%4]
	advanceTo(t, g, game.StepPrecombatMain)
	lands(g, me, "Island", "Island", 2)
	lands(g, me, "Mountain", "Mountain", 1)
	bears := pushSpellAW(g, opp, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	verdict := pushSpellAW(g, opp, game.Card{Name: "Supreme Verdict", TypeLine: "Sorcery", ManaCost: "{1}{W}{W}{U}", OracleID: oracleSupremeVerdict})
	dn := handCard(me, game.Card{Name: "Double Negative", TypeLine: "Instant", ManaCost: "{U}{U}{R}", OracleID: oracleDoubleNegative})
	givePriority(g, me)
	var alone, both string
	for _, m := range movesFrom(legal.EnumerateFor(g, me.ID), dn, legal.KindCast) {
		switch {
		case paramsName(m, verdict) && paramsName(m, bears):
			both = verdictString(m.AnswersNow)
		case paramsName(m, verdict):
			alone = verdictString(m.AnswersNow)
		}
	}
	if alone != "false" || both != "absent" {
		t.Errorf("Double Negative: answers_now %q at Supreme Verdict alone, %q with Grizzly Bears too; want false, absent", alone, both)
	}
}

// TestAnswersNowCounterAtAnAbility: an ability is read as a spell is.
// Stifle at an opponent's trigger keeps its class, and is false while
// their Spider-Punk makes abilities uncounterable (#7787), or while the
// seat's own Voidslime is at the trigger with their Murder in between
// (#7805).
func TestAnswersNowCounterAtAnAbility(t *testing.T) {
	board := func(t *testing.T) (b *kindBoard, st, trig uuid.UUID) {
		t.Helper()
		b = newKindBoard(t, 1, false)
		advanceTo(t, b.g, game.StepPrecombatMain)
		lands(b.g, b.seat, "Island", "Island", 1)
		st = handCard(b.seat, stifle())
		src := battlefieldCard(b.g, b.active, game.Card{Name: "Their Source", TypeLine: "Artifact"})
		return b, st, pushAbilityAW(b.g, b.active, src, game.StackItemTriggered, "their trigger", nil)
	}
	b, st, trig := board(t)
	if got := ownStackVerdict(t, b.g, b.seat, st, legal.KindCast, trig); got != "absent" {
		t.Errorf("Stifle at an opponent's trigger: answers_now %s, want absent", got)
	}
	battlefieldCard(b.g, b.active, game.Card{Name: "Spider-Punk", TypeLine: "Legendary Creature — Spider Human Hero", Power: 2, Toughness: 1, OracleID: oracleSpiderPunk})
	if got := ownStackVerdict(t, b.g, b.seat, st, legal.KindCast, trig); got != "false" {
		t.Errorf("Stifle at an opponent's trigger under Spider-Punk: answers_now %s, want false", got)
	}

	b, st, trig = board(t)
	pushSpellAW(b.g, b.active, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder},
		game.TargetRef{Kind: game.TargetCard, ID: b.bear})
	if got := ownStackVerdict(t, b.g, b.seat, st, legal.KindCast, trig); got != "absent" {
		t.Errorf("Stifle at an opponent's trigger under their Murder: answers_now %s, want absent", got)
	}
	pushSpellAW(b.g, b.seat, game.Card{Name: "Voidslime", TypeLine: "Instant", ManaCost: "{G}{U}{U}", OracleID: oracleVoidslime},
		game.TargetRef{Kind: game.TargetCard, ID: trig})
	if got := ownStackVerdict(t, b.g, b.seat, st, legal.KindCast, trig); got != "false" {
		t.Errorf("Stifle at a trigger your Voidslime targets: answers_now %s, want false", got)
	}
}
