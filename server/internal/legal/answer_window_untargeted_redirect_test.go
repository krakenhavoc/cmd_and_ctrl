package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_untargeted_redirect_test.go — #8085 (the owner's decision
// of 2026-12-25). A cast that can only change targets (Deflecting Swat)
// answers nothing while no item on the stack has one (CR 115.7), though it
// declares `remove`, which otherwise keeps no verdict (Q1). pass44 saw it
// stop the seat under Morska, Undersea Sleuth's upkeep "investigate".

// swatUnderOpponent is an opponent's upkeep with the seat holding
// Deflecting Swat, three Mountains and a creature.
func swatUnderOpponent(t *testing.T) (g *game.Game, me, opp *game.Player, swat, bear, src uuid.UUID) {
	t.Helper()
	g = newTable(t)
	for _, p := range g.Seats {
		clearHand(p)
	}
	opp = g.Seats[g.Turn.ActiveSeat]
	me = g.Seats[(g.Turn.ActiveSeat+1)%4]
	advanceTo(t, g, game.StepUpkeep)
	swat = handCard(me, game.Card{Name: "Deflecting Swat", TypeLine: "Instant", ManaCost: "{2}{R}", OracleID: oracleDeflectingSwatRT})
	lands(g, me, "Mountain", "Mountain", 3)
	bear = battlefieldCard(g, me, creature("Your Bear", "{1}{G}", 2, 2))
	src = battlefieldCard(g, opp, game.Card{Name: "Morska, Undersea Sleuth", TypeLine: "Legendary Creature — Vedalken Fish Detective"})
	return g, me, opp, swat, bear, src
}

func swatVerdict(t *testing.T, g *game.Game, me *game.Player, swat, item uuid.UUID) string {
	t.Helper()
	givePriority(g, me)
	return verdictString(moveNaming(t, g, me.ID, swat, legal.KindCast, item).AnswersNow)
}

func TestAnswersNowSwatWithNoTargetOnTheStackIsFalse(t *testing.T) {
	g, me, opp, swat, _, src := swatUnderOpponent(t)
	trig := pushAbilityAW(g, opp, src, game.StackItemTriggered, "Morska — investigate", nil)
	if got := swatVerdict(t, g, me, swat, trig); got != "false" {
		t.Errorf("Swat at an opponent's untargeted trigger: answers_now %s, want false", got)
	}
}

// A target anywhere on the stack keeps today's stop, on every pick, and
// whoever it is aimed at.
func TestAnswersNowSwatWithATargetOnTheStackKeepsNoVerdict(t *testing.T) {
	g, me, opp, swat, bear, src := swatUnderOpponent(t)
	murder := pushSpellAW(g, opp, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder},
		game.TargetRef{Kind: game.TargetCard, ID: bear})
	if got := swatVerdict(t, g, me, swat, murder); got != "absent" {
		t.Errorf("Swat at an opponent's Murder: answers_now %s, want absent", got)
	}
	trig := pushAbilityAW(g, opp, src, game.StackItemTriggered, "Morska — investigate", nil)
	if got := swatVerdict(t, g, me, swat, trig); got != "absent" {
		t.Errorf("Swat at an untargeted trigger above a Murder: answers_now %s, want absent", got)
	}
}

func TestAnswersNowSwatUnderATargetedPlayerKeepsNoVerdict(t *testing.T) {
	g, me, opp, swat, _, src := swatUnderOpponent(t)
	trig := pushAbilityAW(g, opp, src, game.StackItemTriggered, "target player loses 1 life", nil,
		game.TargetRef{Kind: game.TargetPlayer, ID: g.Seats[(g.Turn.ActiveSeat+2)%4].ID})
	if got := swatVerdict(t, g, me, swat, trig); got != "absent" {
		t.Errorf("Swat at a trigger aimed at another player: answers_now %s, want absent", got)
	}
}

// A counterspell declares `remove` too, and is no redirect: it keeps Q1's
// stop under an untargeted spell.
func TestAnswersNowCounterUnderAnUntargetedSpellKeepsNoVerdict(t *testing.T) {
	g, me, opp, _, _, _ := swatUnderOpponent(t)
	cs := counterspellAndIslands(g, me)
	div := pushSpellAW(g, opp, game.Card{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}"})
	if got := swatVerdict(t, g, me, cs, div); got != "absent" {
		t.Errorf("Counterspell at an untargeted spell: answers_now %s, want absent", got)
	}
}
