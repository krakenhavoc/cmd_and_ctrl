package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// item_text_destroy_test.go covers Config.IndestructibleReadsItemText
// (item_text_destroy.go, #9886): an opposing ability whose text neither
// destroys nor deals damage is no threat an indestructible answer meets.

const (
	okoElk     = "+1: Target artifact or creature loses all abilities and becomes a green Elk creature with base power and toughness 3/3."
	okoDestroy = "−3: Destroy target creature an opponent controls with mana value 3 or greater."
)

func itemTextOff() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.IndestructibleReadsItemText = false })
}

// okoAt is an opponent's planeswalker activation, its row declaring
// nothing, on the stack at the bot's permanent target.
func okoAt(target, text string, board ...protocol.CardView) protocol.GameView {
	oko := protocol.CardView{
		InstanceID: cardID(9), Name: "Oko, Thief of Crowns", Owner: seatID(1).String(), Controller: seatID(1).String(),
		TypeLine: "Legendary Planeswalker — Oko", Counters: map[string]int{"loyalty": 5},
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: text}},
	}
	item := protocol.StackItemView{
		ID: "item-oko", Kind: "activated", Controller: seatID(1).String(), Owner: seatID(1).String(),
		SourceCardID: oko.InstanceID, Label: text, AbilityText: text,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: target}},
	}
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append(board, oko)...), withStackItems(item), withTurn(5, 1, "precombat_main"))
}

// bot288's seed 288104, turn 5: Oko's +1 at Yahenni, which answered with
// its indestructible row. Mondrak's indestructible counter row is the same
// answer without the sacrifice.
func TestSurviveRowDoesNotAnswerAnAbilityThatDestroysNothing(t *testing.T) {
	in := input(0, okoAt(cardID(1), okoElk, mondrak(false)), passMove(0), activate(t, 0, cardID(1), mondrakRow, nil))
	if got := chose(t, in, decide(t, itemTextOff(), in)); got != mondrakRow {
		t.Fatalf("with the switch off chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("under Oko's +1 chose %q, want the indestructible row kept", got)
	}
	// An ability that destroys is still answered.
	in = input(0, okoAt(cardID(1), okoDestroy, mondrak(false)), passMove(0), activate(t, 0, cardID(1), mondrakRow, nil))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != mondrakRow {
		t.Errorf("under a destroy ability chose %q, want the indestructible row", got)
	}
}

// Flawless Maneuver's indestructible, with a commander out, under the same
// +1 at the commander.
func TestIndestructibleShieldDoesNotAnswerAnAbilityThatDestroysNothing(t *testing.T) {
	v := okoAt(cardID(1), okoElk, maneuverBoard()...)
	withManeuver(&v)
	in := input(0, v, passMove(0), castMove(t, 0, cardID(20), castManeuver))
	if got := chose(t, in, decide(t, itemTextOff(), in)); got != castManeuver {
		t.Fatalf("with the switch off chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("under Oko's +1 at the commander chose %q, want the shield kept", got)
	}
	v = okoAt(cardID(1), okoDestroy, maneuverBoard()...)
	withManeuver(&v)
	in = input(0, v, passMove(0), castMove(t, 0, cardID(20), castManeuver))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != castManeuver {
		t.Errorf("under a destroy ability at the commander chose %q, want the shield cast", got)
	}
}

// A damage ability is still a threat indestructible answers.
func TestIndestructibleStillAnswersADamageAbility(t *testing.T) {
	const ping = "{T}: This creature deals 5 damage to target creature."
	in := input(0, okoAt(cardID(1), ping, mondrak(false)), passMove(0), activate(t, 0, cardID(1), mondrakRow, nil))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != mondrakRow {
		t.Errorf("under a damage ability chose %q, want the indestructible row", got)
	}
}

func TestIndestructibleReadsItemTextIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().IndestructibleReadsItemText || !heuristic.DefaultConfig().IndestructibleReadsItemText {
		t.Error("IndestructibleReadsItemText: want on in DefaultConfig and off in BaselineConfig")
	}
}
