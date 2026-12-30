package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_trigger_pick_test.go is #10224 (ward_trigger_pick.go): a trigger's
// pick of a life-ward permanent agrees with the confirm the ward asks.

const (
	tapRowLabel  = "Tap target nonland permanent an opponent controls"
	exileRowText = "Exile target creature an opponent controls until this Saga leaves the battlefield"
)

// lifeWarded is dsc-endless-punishment's Valgavoth, Harrower of Souls: a
// 9/9 flying commander with "Ward—Pay 2 life".
func lifeWarded() protocol.CardView {
	return creature(cardID(1), 1, "Valgavoth, Harrower of Souls", 9, 9, commander(), func(c *protocol.CardView) {
		c.ManaCost = "{4}{B}{R}"
		c.Abilities = []string{"flying", "ward"}
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Ward—Pay 2 life"}}
	})
}

// triggerSource is the bot's permanent whose one targeting trigger is row.
func triggerSource(label string, pp *protocol.PurposeView) protocol.CardView {
	return creature(cardID(9), 0, "Junk Winder", 5, 5, func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: label, Purpose: pp}}
	})
}

// triggerPickAt is the source's pick between Valgavoth and a 2/2, with the
// bot on life and a 4/4 flier of seat 1's beside them.
func triggerPickAt(t *testing.T, life int, label string, pp *protocol.PurposeView) aiseat.Input {
	t.Helper()
	src, valg := triggerSource(label, pp), lifeWarded()
	bear := creature(cardID(2), 1, "Bear", 2, 2)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withLife(40))},
		withBattlefield(src, valg, bear), withTurn(6, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "pick", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "target permanent",
			Source: src.InstanceID, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: []string{valg.InstanceID, bear.InstanceID}},
		}))
	return input(0, v,
		choiceMove(t, 0, "pick", "at Valgavoth", map[string]any{"target": cardTarget(valg.InstanceID)}),
		choiceMove(t, 0, "pick", "at the Bear", map[string]any{"target": cardTarget(bear.InstanceID)}))
}

// triggerWardConfirm is the same board once the trigger is on the stack at
// Valgavoth and the ward asks for its 2 life.
func triggerWardConfirm(t *testing.T, life int, label string, pp *protocol.PurposeView) aiseat.Input {
	t.Helper()
	src, valg := triggerSource(label, pp), lifeWarded()
	bear := creature(cardID(2), 1, "Bear", 2, 2)
	item := protocol.StackItemView{
		ID: "item-trigger", Kind: "triggered", Controller: seatID(0).String(), Owner: seatID(0).String(),
		SourceCardID: src.InstanceID, Label: src.Name + " — " + label,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: valg.InstanceID}},
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withLife(40))},
		withBattlefield(src, valg, bear), withStackItems(item), withTurn(6, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "ward", Kind: "confirm", Chooser: seatID(0).String(), Source: valg.InstanceID,
			Reason: "Ward — pay 2 life, or it is countered", AcceptLabel: "Pay 2 life",
			DeclineLabel: "Let it be countered", LifeCost: 2,
		}))
	pay := choiceMove(t, 0, "ward", "Pay 2 life", map[string]any{"apply": true})
	pay.Cost = &legal.MoveCost{Life: 2}
	return input(0, v, pay, choiceMove(t, 0, "ward", "Let it be countered", map[string]any{"apply": false}))
}

// Seeds 17511306 and 17511309: a tap or goad trigger at Valgavoth. At each
// life the pick goes at Valgavoth only when the confirm would then pay, and
// at some life the confirm declines, so the pick moves to the Bear. With
// CastReadsWardAnswer off the pick is at Valgavoth there, as before.
func TestATriggersPickAgreesWithItsLifeWardsConfirm(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.CastReadsWardAnswer = false
	declined := 0
	for life := 3; life <= 40; life++ {
		pays := chose(t, triggerWardConfirm(t, life, tapRowLabel, nil), decide(t, heuristic.New(), triggerWardConfirm(t, life, tapRowLabel, nil))) == "Pay 2 life"
		in := triggerPickAt(t, life, tapRowLabel, nil)
		got := chose(t, in, decide(t, heuristic.New(), in))
		if !pays && got == "at Valgavoth" {
			t.Errorf("%d life: the pick went at Valgavoth, whose 2 life the confirm then declines", life)
		}
		if !pays {
			declined++
			if old := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); old != "at Valgavoth" {
				t.Logf("%d life: with CastReadsWardAnswer off the pick chose %q", life, old)
			}
		}
	}
	if declined == 0 {
		t.Fatalf("the confirm paid at every life from 3 to 40; the test needs a life it declines at")
	}
}

// Seed 17510203: Summon: Ixion's chapter I, an exile until the Saga leaves,
// at Valgavoth. The confirm reads the trigger's row as the bot's removal and
// pays for what exiling the commander is worth; with WardPaysForRemoval off
// it declines, as in the seed. The pick then goes at Valgavoth.
func TestATriggersOwnExileRowPaysItsLifeWard(t *testing.T) {
	exile := &protocol.PurposeView{ExilesUntilLeaves: true}
	off := heuristic.DefaultConfig()
	off.WardPaysForRemoval = false
	for _, life := range []int{8, 12, 27} {
		in := triggerWardConfirm(t, life, exileRowText, exile)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pay 2 life" {
			t.Errorf("%d life: the exile's ward confirm chose %q, want the 2 life paid", life, got)
		}
		pick := triggerPickAt(t, life, exileRowText, exile)
		if got := chose(t, pick, decide(t, heuristic.New(), pick)); got != "at Valgavoth" {
			t.Errorf("%d life: the exile picked %q, want Valgavoth", life, got)
		}
	}
	in := triggerWardConfirm(t, 8, exileRowText, exile)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Let it be countered" {
		t.Logf("WardPaysForRemoval off at 8 life chose %q", got)
	}
	// A tap row is no removal: the confirm prices the life alone.
	if got := chose(t, triggerWardConfirm(t, 3, tapRowLabel, nil), decide(t, heuristic.New(), triggerWardConfirm(t, 3, tapRowLabel, nil))); got != "Let it be countered" {
		t.Errorf("3 life: the tap's ward confirm chose %q, want the decline", got)
	}
}
