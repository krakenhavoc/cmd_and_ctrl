package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shield_one_removal_test.go is #10431 (Config.ShieldKeepsFromOneRemoval,
// shield_option.go): a team shield is kept from one removal spell at a
// minor creature as it is from a minor combat save. Seed 520004106, R5:
// jund-landfall at 37 life cast Heroic Intervention for a Lightning Bolt
// at Nissa, Resurgent Animist (a save of about 3.5) beside the rest of
// its board, with the opponents holding 4, 6 and 6 cards.

func boltAt(id, target string) (protocol.CardView, protocol.StackItemView) {
	b := spell(id, 1, "Lightning Bolt", "{R}")
	b.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Damage: 3}}}
	return b, protocol.StackItemView{ID: "item-" + id, Kind: "spell", Controller: seatID(1).String(), SourceCardID: id,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: target}}}
}

func oneRemovalTable(t *testing.T, nissa protocol.CardView, bolts ...string) aiseat.Input {
	t.Helper()
	board := append(openPlains(2), nissa)
	for i := range 5 {
		board = append(board, creature(cardID(40+i), 0, "Bear", 2, 2))
	}
	var stack []protocol.CardView
	var items []protocol.StackItemView
	for i, target := range bolts {
		c, it := boltAt(cardID(30+i), target)
		stack, items = append(stack, c), append(items, it)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(heroicIntervention(cardID(20))), withLife(37)),
		newSeat(1, withLife(30), withHandCount(4)), newSeat(2, withLife(30), withHandCount(6)), newSeat(3, withLife(30), withHandCount(6))},
		withBattlefield(board...), withStack(stack...), withStackItems(items...), withTurn(17, 1, "end"))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, cardID(20), "Cast Heroic Intervention"))
}

func nissaCard() protocol.CardView {
	return creature(cardID(1), 0, "Nissa, Resurgent Animist", 3, 3)
}

func TestTeamShieldIsKeptFromOneBoltAtAMinorCreature(t *testing.T) {
	in := oneRemovalTable(t, nissaCard(), cardID(1))
	off := withConfig(func(c *heuristic.Config) { c.ShieldKeepsFromOneRemoval = false })
	if got := chose(t, in, decide(t, off, in)); got != "Cast Heroic Intervention" {
		t.Fatalf("with ShieldKeepsFromOneRemoval off chose %q: the test shows nothing", got)
	}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Pass priority" {
		t.Errorf("chose %q (%s), want Heroic Intervention kept for a sweep", chose(t, in, d), d.Reason)
	}
}

// Two removal items at once, or one at the bot's commander, is the
// moment the shield is for.
func TestTeamShieldIsCastUnderTwoRemovalItemsOrForTheCommander(t *testing.T) {
	cmdr := nissaCard()
	cmdr.IsCommander = true
	for name, in := range map[string]aiseat.Input{
		"two bolts":        oneRemovalTable(t, nissaCard(), cardID(1), cardID(40)),
		"at the commander": oneRemovalTable(t, cmdr, cardID(1)),
	} {
		if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Cast Heroic Intervention" || strings.Contains(d.Reason, "#9908") {
			t.Errorf("%s: chose %q (%s), want the shield cast", name, chose(t, in, d), d.Reason)
		}
	}
}

func TestShieldKeepsFromOneRemovalIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().ShieldKeepsFromOneRemoval || heuristic.BaselineConfig().ShieldKeepsFromOneRemoval {
		t.Error("ShieldKeepsFromOneRemoval: want on in DefaultConfig and off in BaselineConfig")
	}
}

// Seed 520001103, R6: boros-voltron at 30 life cast Teferi's Protection
// for a Naturalize at Rabbit Battery, a 1/1 equipment creature, with the
// opponents holding 2, 4 and 1 cards. Its save was about 3.8; a 3/3 here
// prices near that.
func TestTeferisProtectionIsKeptFromANaturalizeAtRabbitBattery(t *testing.T) {
	tp := spell(cardID(20), 0, "Teferi's Protection", "{2}{W}")
	tp.Purpose = &protocol.PurposeView{Answers: &[]string{"protect", "survive"}}
	battery := creature(cardID(1), 0, "Rabbit Battery", 3, 3)
	battery.TypeLine = "Artifact Creature — Equipment Rabbit"
	board := append(openPlains(3), battery)
	for i := range 5 {
		board = append(board, creature(cardID(40+i), 0, "Soldier", 2, 2))
	}
	nat := spell(cardID(30), 3, "Naturalize", "{1}{G}")
	item := protocol.StackItemView{ID: "item-nat", Kind: "spell", Controller: seatID(3).String(), SourceCardID: nat.InstanceID,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: battery.InstanceID}}}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(tp), withLife(30)),
		newSeat(1, withLife(30), withHandCount(2)), newSeat(2, withLife(30), withHandCount(4)), newSeat(3, withLife(30), withHandCount(1))},
		withBattlefield(board...), withStack(nat), withStackItems(item), withTurn(23, 3, "end"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0), castMove(t, 0, cardID(20), "Cast Teferi's Protection"))
	off := withConfig(func(c *heuristic.Config) { c.ShieldKeepsFromOneRemoval = false })
	if got := chose(t, in, decide(t, off, in)); got != "Cast Teferi's Protection" {
		t.Fatalf("with ShieldKeepsFromOneRemoval off chose %q: the test shows nothing", got)
	}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Pass priority" {
		t.Errorf("chose %q (%s), want Teferi's Protection kept for a sweep", chose(t, in, d), d.Reason)
	}
}
