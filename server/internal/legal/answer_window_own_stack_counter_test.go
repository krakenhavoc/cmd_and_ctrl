package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_own_stack_counter_test.go — #7467. A counter whose only
// legal target is the seat's own spell held smart auto-pass under an
// opponent's item: pass24 (seed 7530305, turn 7) saw Negate stop its
// holder under an opponent's Consecrated Sphinx trigger, its only target
// the holder's own Enter the Enigma below. Countering your own spell
// answers nothing the opponent did, and with your own items alone on the
// stack the client already passes.

// ownStackBoard is an opponent's precombat main phase with the seat
// holding priority, Counterspell in hand, two Islands, and its own
// Divination on the stack.
func ownStackBoard(t *testing.T) (g *game.Game, me, opp *game.Player, cs, div uuid.UUID) {
	t.Helper()
	g = newTable(t)
	for _, p := range g.Seats {
		clearHand(p)
	}
	opp = g.Seats[g.Turn.ActiveSeat]
	me = g.Seats[(g.Turn.ActiveSeat+1)%4]
	advanceTo(t, g, game.StepPrecombatMain)
	lands(g, me, "Island", "Island", 2)
	cs = handCard(me, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: oracleCounterspell})
	div = pushSpellAW(g, me, game.Card{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}"})
	return g, me, opp, cs, div
}

func ownStackVerdict(t *testing.T, g *game.Game, me *game.Player, source uuid.UUID, kind legal.Kind, target uuid.UUID) string {
	t.Helper()
	givePriority(g, me)
	return verdictString(moveNaming(t, g, me.ID, source, kind, target).AnswersNow)
}

func TestAnswersNowCounterAtYourOwnSpellUnderAnOpponentsTrigger(t *testing.T) {
	g, me, opp, cs, div := ownStackBoard(t)
	src := battlefieldCard(g, opp, game.Card{Name: "Consecrated Sphinx", TypeLine: "Creature — Sphinx", Power: 4, Toughness: 6})
	pushAbilityAW(g, opp, src, game.StackItemTriggered, "Consecrated Sphinx — draw two cards", nil)
	if got := ownStackVerdict(t, g, me, cs, legal.KindCast, div); got != "false" {
		t.Errorf("Counterspell at your own Divination under an opponent's trigger: answers_now %s, want false", got)
	}
}

func TestAnswersNowCounterUnderAnOpponentsSpell(t *testing.T) {
	g, me, opp, cs, div := ownStackBoard(t)
	bears := pushSpellAW(g, opp, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	if got := ownStackVerdict(t, g, me, cs, legal.KindCast, div); got != "false" {
		t.Errorf("Counterspell at your own Divination over an opponent's spell: answers_now %s, want false", got)
	}
	// Q1: a counter at the opponent's spell keeps no verdict, so it stops.
	if got := ownStackVerdict(t, g, me, cs, legal.KindCast, bears); got != "absent" {
		t.Errorf("Counterspell at an opponent's Grizzly Bears: answers_now %s, want absent", got)
	}
}

// TestAnswersNowCounterAtYourOwnSpellAnOpponentTargets: an opponent's
// Counterspell at your Divination makes a move at the Divination a
// possible save (a copy or Remand), so it keeps its class.
func TestAnswersNowCounterAtYourOwnSpellAnOpponentTargets(t *testing.T) {
	g, me, opp, cs, div := ownStackBoard(t)
	theirs := pushSpellAW(g, opp, game.Card{Name: "Counterspell", TypeLine: "Instant", ManaCost: "{U}{U}", OracleID: oracleCounterspell},
		game.TargetRef{Kind: game.TargetCard, ID: div})
	if got := ownStackVerdict(t, g, me, cs, legal.KindCast, div); got != "absent" {
		t.Errorf("Counterspell at your own Divination an opponent counters: answers_now %s, want absent", got)
	}
	if got := ownStackVerdict(t, g, me, cs, legal.KindCast, theirs); got != "absent" {
		t.Errorf("Counterspell at the opponent's Counterspell: answers_now %s, want absent", got)
	}
}

// TestAnswersNowCounterAtYourOwnStackAlone: with only your own items on
// the stack nothing changes (the client passes there, #4186).
func TestAnswersNowCounterAtYourOwnStackAlone(t *testing.T) {
	g, me, _, cs, div := ownStackBoard(t)
	if got := ownStackVerdict(t, g, me, cs, legal.KindCast, div); got != "absent" {
		t.Errorf("Counterspell at your own Divination alone on the stack: answers_now %s, want absent", got)
	}
}

// TestAnswersNowStackRowsAtYourOwnSpell: an activated counter that
// declares a kind (here combat_grant, matched only by targets_stack)
// turns false at your own spell under an opponent's trigger; a row whose
// slot copies its pick keeps its match (#6999's copy clause).
func TestAnswersNowStackRowsAtYourOwnSpell(t *testing.T) {
	g, me, opp, _, div := ownStackBoard(t)
	counter := battlefieldCard(g, me, game.Card{
		Name: "Counter Relic", TypeLine: "Artifact",
		ActivatedAbilities: []game.ActivatedAbilityShape{{
			Label:   "Counter target spell.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant},
			Targets: effects.TargetSpell("target spell"),
			Effect:  func(*game.Game, *game.StackItem) error { return nil },
		}},
	})
	copier := battlefieldCard(g, me, game.Card{
		Name: "Copy Relic", TypeLine: "Artifact",
		ActivatedAbilities: []game.ActivatedAbilityShape{{
			Label:   "Copy target spell.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant, Targets: game.ForTargets(effects.CopiesTarget(0))},
			Targets: effects.TargetSpell("target spell"),
			Effect:  func(*game.Game, *game.StackItem) error { return nil },
		}},
	})
	src := battlefieldCard(g, opp, game.Card{Name: "Consecrated Sphinx", TypeLine: "Creature — Sphinx", Power: 4, Toughness: 6})
	pushAbilityAW(g, opp, src, game.StackItemTriggered, "Consecrated Sphinx — draw two cards", nil)
	if got := ownStackVerdict(t, g, me, counter, legal.KindActivate, div); got != "false" {
		t.Errorf("Counter Relic at your own Divination under an opponent's trigger: answers_now %s, want false", got)
	}
	if got := ownStackVerdict(t, g, me, copier, legal.KindActivate, div); got != "true" {
		t.Errorf("Copy Relic at your own Divination under an opponent's trigger: answers_now %s, want true", got)
	}
}
