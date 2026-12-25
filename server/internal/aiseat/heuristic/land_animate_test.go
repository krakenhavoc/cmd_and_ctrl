package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_animate_test.go is Config.PriceLandAnimation (#8351, #8352): a
// creature land's own animation row is priced by the fight it makes.

const mutavaultLabel = "{1}: This land becomes a 2/2 creature with all creature types until end of turn. It's still a land."

// mutavault is an untapped Mutavault of seat 0 with its animation row.
func mutavault() protocol.CardView {
	answers := []string{"animate"}
	c := emptyWhenRow(manaLand(cardID(1), 0, "Mutavault", "Land", "{C}"), mutavaultLabel, "{1}",
		protocol.PurposeView{Answers: &answers, EmptyWhen: "without_combat"})
	c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{C}"}}
	return c
}

func landAnimationOff() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceLandAnimation = false })
}

// Seed 14300307, turn 11 (#8352): at 4 life against 9 power from five
// attackers, with two ground blockers, the bot takes 5 and dies; Mutavault
// as a third blocker leaves 3 coming.
func TestACreatureLandIsAnimatedToBlockLethal(t *testing.T) {
	flier := creature(cardID(23), 1, "Mirkwood Bats", 2, 3, attacking(0), withAbilities("flying"))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(4)), newSeat(1)},
		withBattlefield(mutavault(), land(cardID(10), 0), land(cardID(11), 0),
			creature(cardID(30), 0, "Sai, Master Thopterist", 1, 4), creature(cardID(31), 0, "Stridehangar Automaton", 1, 4),
			creature(cardID(20), 1, "Mishra's Factory", 2, 2, attacking(0)), creature(cardID(21), 1, "Teysa Karlov", 2, 4, attacking(0)),
			creature(cardID(22), 1, "Elas il-Kor", 2, 2, attacking(0)), flier, creature(cardID(24), 1, "Elenda", 1, 1, attacking(0))),
		withTurn(11, 1, "declare_attackers"), withUpcoming("declare_blockers", "combat_damage", "end_combat", "postcombat_main", "end"))
	move := activate(t, 0, cardID(1), "Mutavault: "+mutavaultLabel, nil)
	in := input(0, v, passMove(0), move)
	if got := chose(t, in, decide(t, landAnimationOff(), in)); got != passMove(0).Label {
		t.Fatalf("switch off: chose %q, want a pass: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != move.Label {
		t.Errorf("switch on: chose %q, want Mutavault animated to block", got)
	}

	// Two attackers fewer, the two blockers already hold the damage below
	// lethal, and the land stays a land.
	v.Battlefield.Cards = v.Battlefield.Cards[:len(v.Battlefield.Cards)-2]
	v.Battlefield.Count = len(v.Battlefield.Cards)
	in = input(0, v, passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("no lethal coming: chose %q, want a pass", got)
	}
}

// Seed 14300302, turns 14–16 (#8351): Shambling Vent animated as the turn's
// last mana sink, then kept home. An attack into a bigger untapped blocker
// is worth nothing, so the land is not animated; an open seat's is.
func TestACreatureLandIsAnimatedOnlyForAnAttack(t *testing.T) {
	combat := []string{"begin_combat", "declare_attackers", "declare_blockers", "combat_damage", "end_combat", "postcombat_main", "end"}
	board := func(opp ...protocol.CardView) protocol.GameView {
		bf := append([]protocol.CardView{mutavault(), land(cardID(10), 0), land(cardID(11), 0)}, opp...)
		return newView([]protocol.PlayerView{newSeat(0, withLife(40)), newSeat(1, withLife(40))},
			withBattlefield(bf...), withTurn(14, 0, "precombat_main"), withUpcoming(combat...))
	}
	move := activate(t, 0, cardID(1), "Mutavault: "+mutavaultLabel, nil)

	walled := input(0, board(creature(cardID(20), 1, "Wall of Omens", 0, 4), creature(cardID(21), 1, "Ogre", 5, 5)), passMove(0), move)
	if got := chose(t, walled, decide(t, landAnimationOff(), walled)); got != move.Label {
		t.Fatalf("switch off: chose %q, want the flat sink taken: the test shows nothing", got)
	}
	if got := chose(t, walled, decide(t, heuristic.New(), walled)); got != passMove(0).Label {
		t.Errorf("into a 5/5 and a 0/4: chose %q, want a pass", got)
	}

	open := input(0, board(), passMove(0), move)
	if got := chose(t, open, decide(t, heuristic.New(), open)); got != move.Label {
		t.Errorf("an open seat: chose %q, want Mutavault animated to attack", got)
	}
}

func TestBaselineLeavesPriceLandAnimationOff(t *testing.T) {
	if heuristic.BaselineConfig().PriceLandAnimation {
		t.Error("BaselineConfig prices land animation; it is the pre-S66 heuristic")
	}
	if !heuristic.DefaultConfig().PriceLandAnimation {
		t.Error("DefaultConfig prices land animation (#8351, #8352)")
	}
}
