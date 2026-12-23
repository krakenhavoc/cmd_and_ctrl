package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_spellskite_redirect_test.go — #7416. Spellskite's
// "{U/P}: Change a target of target spell or ability to this creature"
// is a redirect, not a counter: it answers now only when the item it
// picks is an opponent's and targets the seat or something of the
// seat's. pass19 (seed 1910101) saw it stop the seat under an opponent's
// untargeted Treasure and draw triggers, its own items and its own
// Spellskite activation already on the stack: 242 idle stops in 72
// games.

const oracleSpellskiteRD = "e0aa6ce0-ca31-433b-ac6c-32b8675cdb71"

// skiteBoard is an opponent's precombat main phase with the seat
// holding priority, Spellskite and an Island on its battlefield, and a
// creature of its own to be aimed at.
func skiteBoard(t *testing.T) (g *game.Game, me, opp, other *game.Player, skite, bear uuid.UUID) {
	t.Helper()
	g = newTable(t)
	for _, p := range g.Seats {
		clearHand(p)
	}
	opp = g.Seats[g.Turn.ActiveSeat]
	me = g.Seats[(g.Turn.ActiveSeat+1)%4]
	other = g.Seats[(g.Turn.ActiveSeat+2)%4]
	advanceTo(t, g, game.StepPrecombatMain)
	skite = battlefieldCard(g, me, game.Card{Name: "Spellskite", TypeLine: "Artifact Creature — Phyrexian Horror", ManaCost: "{2}", OracleID: oracleSpellskiteRD, Toughness: 4})
	bear = battlefieldCard(g, me, game.Card{Name: "Your Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	lands(g, me, "Island", "Island", 1)
	return g, me, opp, other, skite, bear
}

func skiteVerdict(t *testing.T, g *game.Game, me *game.Player, skite, item uuid.UUID) string {
	t.Helper()
	givePriority(g, me)
	return verdictString(moveNaming(t, g, me.ID, skite, legal.KindActivate, item).AnswersNow)
}

func TestAnswersNowSpellskiteUnderAnOpponentsRemovalAtYourCreature(t *testing.T) {
	g, me, opp, _, skite, bear := skiteBoard(t)
	murder := pushSpellAW(g, opp, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}"},
		game.TargetRef{Kind: game.TargetCard, ID: bear})
	if got := skiteVerdict(t, g, me, skite, murder); got != "true" {
		t.Errorf("Spellskite at an opponent's Murder on your creature: answers_now %s, want true", got)
	}
}

func TestAnswersNowSpellskiteUnderAnOpponentsBurnAtYou(t *testing.T) {
	g, me, opp, _, skite, _ := skiteBoard(t)
	bolt := pushSpellAW(g, opp, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}"},
		game.TargetRef{Kind: game.TargetPlayer, ID: me.ID})
	if got := skiteVerdict(t, g, me, skite, bolt); got != "true" {
		t.Errorf("Spellskite at an opponent's Bolt at you: answers_now %s, want true", got)
	}
}

func TestAnswersNowSpellskiteUnderRemovalAtAnotherPlayersCreature(t *testing.T) {
	g, me, opp, other, skite, _ := skiteBoard(t)
	theirs := battlefieldCard(g, other, game.Card{Name: "Their Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	murder := pushSpellAW(g, opp, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}"},
		game.TargetRef{Kind: game.TargetCard, ID: theirs})
	if got := skiteVerdict(t, g, me, skite, murder); got != "false" {
		t.Errorf("Spellskite at an opponent's Murder on another player's creature: answers_now %s, want false", got)
	}
}

func TestAnswersNowSpellskiteUnderAnOpponentsUntargetedTrigger(t *testing.T) {
	g, me, opp, _, skite, _ := skiteBoard(t)
	src := battlefieldCard(g, opp, game.Card{Name: "Mahadi", TypeLine: "Legendary Creature — Cat Merchant"})
	trig := pushAbilityAW(g, opp, src, game.StackItemTriggered, "Mahadi — a Treasure for each creature that died this turn", nil)
	if got := skiteVerdict(t, g, me, skite, trig); got != "false" {
		t.Errorf("Spellskite at an opponent's untargeted trigger: answers_now %s, want false (CR 115.7)", got)
	}
}

// TestAnswersNowSpellskiteOverItsOwnActivation: with the seat's own
// Spellskite activation on top of an opponent's Murder, a second
// activation aimed at the first moves nothing of an opponent's, and one
// aimed at the Murder adds nothing to the redirect already on its way.
func TestAnswersNowSpellskiteOverItsOwnActivation(t *testing.T) {
	g, me, opp, _, skite, bear := skiteBoard(t)
	murder := pushSpellAW(g, opp, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}"},
		game.TargetRef{Kind: game.TargetCard, ID: bear})
	own := pushAbilityAW(g, me, skite, game.StackItemActivated, "{U/P}: Change a target of target spell or ability to this creature.", nil,
		game.TargetRef{Kind: game.TargetCard, ID: murder})
	if got := skiteVerdict(t, g, me, skite, own); got != "false" {
		t.Errorf("Spellskite at your own Spellskite activation: answers_now %s, want false", got)
	}
	if got := skiteVerdict(t, g, me, skite, murder); got != "false" {
		t.Errorf("a second Spellskite at the Murder your own activation already moves: answers_now %s, want false", got)
	}
}
