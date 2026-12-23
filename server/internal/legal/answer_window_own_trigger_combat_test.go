package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_own_trigger_combat_test.go — #7434, ADR 0009's amendment
// of 2026-12-23. With the seat's own trigger on top of the stack and no
// opponent's item on it, a move that matches only through the window
// (Boros Reckoner's first strike while it attacks, pass21's seed 2110205
// t8 under the seat's own Frontier Warmonger triggers) is no play the
// trigger changes or loses: the seat gets priority again in the same
// step once the trigger resolves (CR 117.3b), where the combat still
// matches it. So it carries answers_now false and the own-stack
// carve-out passes. An opponent's item on the stack, or a trigger of the
// seat's own that targets its creature, keeps the verdict.

const (
	oracleBorosReckonerOT     = "5f079a75-899e-467d-b443-3b87ce2fb548"
	oracleFrontierWarmongerOT = "9cb741ae-14d6-4a8d-bfad-703abfe3682c"

	warmongerTrigLabel = "Frontier Warmonger — the attacking creature gains menace until end of turn"
)

// reckonerAttackBoard is the seat's declare attackers step with Boros
// Reckoner attacking an opponent, a Mountain to pay its {R/W}, and
// Frontier Warmonger on the battlefield.
func reckonerAttackBoard(t *testing.T) (g *game.Game, me, opp *game.Player, reckoner, warmonger uuid.UUID) {
	t.Helper()
	g, me, opp = ownTopBoard(t, game.StepDeclareAttackers)
	reckoner = battlefieldCard(g, me, game.Card{Name: "Boros Reckoner", TypeLine: "Creature — Minotaur Wizard", OracleID: oracleBorosReckonerOT, Power: 3, Toughness: 3})
	warmonger = battlefieldCard(g, me, game.Card{Name: "Frontier Warmonger", TypeLine: "Creature — Human Warrior", OracleID: oracleFrontierWarmongerOT, Power: 4, Toughness: 4})
	lands(g, me, "Mountain", "Mountain", 1)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == reckoner {
				g.Battlefield.Cards[i].AttackingTarget = opp.ID
			}
		}
	})
	return g, me, opp, reckoner, warmonger
}

// reckonerVerdict is the verdict on Boros Reckoner's first-strike move.
func reckonerVerdict(t *testing.T, g *game.Game, me *game.Player, reckoner uuid.UUID) string {
	t.Helper()
	givePriority(g, me)
	ms := movesFrom(legal.EnumerateFor(g, me.ID), reckoner, legal.KindActivate)
	if len(ms) != 1 {
		t.Fatalf("Boros Reckoner offers %d activations, want 1", len(ms))
	}
	return verdictString(ms[0].AnswersNow)
}

func TestAnswersNowFirstStrikeOnYourAttackerWithTheStackEmpty(t *testing.T) {
	g, me, _, reckoner, _ := reckonerAttackBoard(t)
	if v := reckonerVerdict(t, g, me, reckoner); v != "true" {
		t.Errorf("first strike on your attacker in declare attackers, stack empty: answers_now %s, want true", v)
	}
}

func TestAnswersNowFirstStrikeOnYourAttackerUnderYourOwnAttackTrigger(t *testing.T) {
	g, me, _, reckoner, warmonger := reckonerAttackBoard(t)
	pushAbilityAW(g, me, warmonger, game.StackItemTriggered, warmongerTrigLabel, nil)
	if v := reckonerVerdict(t, g, me, reckoner); v != "false" {
		t.Errorf("first strike on your attacker under your own Frontier Warmonger trigger: answers_now %s, want false (the same step gives it back once the trigger resolves)", v)
	}
}

func TestAnswersNowFirstStrikeOnYourAttackerUnderYourTriggerOverAnOpponentsItem(t *testing.T) {
	g, me, opp, reckoner, warmonger := reckonerAttackBoard(t)
	src := battlefieldCard(g, opp, game.Card{Name: "Their Rock", TypeLine: "Artifact"})
	pushAbilityAW(g, opp, src, game.StackItemTriggered, "their trigger", nil)
	pushAbilityAW(g, me, warmonger, game.StackItemTriggered, warmongerTrigLabel, nil)
	if v := reckonerVerdict(t, g, me, reckoner); v != "true" {
		t.Errorf("first strike on your attacker under your own trigger with an opponent's item below it: answers_now %s, want true", v)
	}
}

func TestAnswersNowFirstStrikeOnYourAttackerUnderYourOwnTriggerAimedAtIt(t *testing.T) {
	g, me, _, reckoner, warmonger := reckonerAttackBoard(t)
	pushAbilityAW(g, me, warmonger, game.StackItemTriggered, "your trigger — it deals 3 damage to any target", nil,
		game.TargetRef{Kind: game.TargetCard, ID: reckoner})
	if v := reckonerVerdict(t, g, me, reckoner); v != "true" {
		t.Errorf("first strike on your attacker under your own trigger aimed at your creature: answers_now %s, want true (a save from it is a play the trigger would lose)", v)
	}
}

func TestAnswersNowFirstStrikeUnderYourOwnTriggerAimedAtAnOpponent(t *testing.T) {
	g, me, opp, reckoner, warmonger := reckonerAttackBoard(t)
	pushAbilityAW(g, me, warmonger, game.StackItemTriggered, "your trigger — it deals 3 damage to any target", nil,
		game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID})
	if v := reckonerVerdict(t, g, me, reckoner); v != "false" {
		t.Errorf("first strike on your attacker under your own trigger aimed at an opponent: answers_now %s, want false", v)
	}
}
