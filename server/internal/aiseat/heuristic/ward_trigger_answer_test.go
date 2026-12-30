package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_trigger_answer_test.go is #10224 (data175): the bot's own trigger
// picks a "Ward—Pay 2 life" permanent exactly when its confirm then pays.

const (
	ixionName  = "Summon: Ixion"
	ixionLabel = "I: Aerospark — exile target creature an opponent controls until this Saga leaves the battlefield"
	winderName = "Junk Winder"
	winderTap  = "tap target nonland permanent an opponent controls; it doesn't untap during its controller's next untap step"
)

// ixionSaga is Summon: Ixion as the catalog row declares chapter I.
func ixionSaga() protocol.CardView {
	return creature(cardID(8), 0, ixionName, 3, 3, func(c *protocol.CardView) {
		c.TypeLine = "Enchantment Creature — Saga Summon"
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: ixionLabel,
			Purpose: &protocol.PurposeView{ExilesUntilLeaves: true}}}
	})
}

func winderCard() protocol.CardView {
	return creature(cardID(8), 0, winderName, 5, 5, func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: winderTap}}
	})
}

// triggerWardPrompt is the ward's confirm on source's trigger at Valgavoth,
// on an opponent's turn (so the plain confirm reads the attack coming).
func triggerWardPrompt(t *testing.T, life int, source protocol.CardView, label string) aiseat.Input {
	in := wardPrompt(t, life, protocol.StackItemView{
		Kind: "triggered", SourceCardID: source.InstanceID, Label: source.Name + " — " + label,
	}, func(v *protocol.GameView) { v.Battlefield.Cards = append(v.Battlefield.Cards, source) })
	in.View.Turn.ActiveSeat, in.View.Turn.PriorityHolder = 1, 0
	return in
}

// triggerWardPick is source's pick_target over Valgavoth and a 1/1, on
// the same turn.
func triggerWardPick(t *testing.T, life int, source protocol.CardView, label string) aiseat.Input {
	t.Helper()
	valg := wardedValgavoth()
	ogre := creature(cardID(2), 1, "Squirrel", 1, 1)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withLife(40)), newSeat(2, withLife(28))},
		withBattlefield(source, valg, ogre), withTurn(9, 1, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "pick", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "target creature an opponent controls",
			Source: source.InstanceID, SharedTargetKey: "x|triggered|0|" + source.Name + " — " + label + "|step0",
			PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: []string{valg.InstanceID, ogre.InstanceID}},
		}))
	return input(0, v,
		choiceMove(t, 0, "pick", "at Valgavoth", map[string]any{"target": cardTarget(valg.InstanceID)}),
		choiceMove(t, 0, "pick", "at the Squirrel", map[string]any{"target": cardTarget(ogre.InstanceID)}),
	)
}

// Seed 17510203, round 10: Ixion's chapter I at Valgavoth, the bot on 27
// life, declined at -4.14. The row's exile is the bot's own answer, so the
// confirm pays for it as it pays for a removal spell's.
func TestATriggerWhoseRowExilesPaysTheWard(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.WardPaysForHarm = false })
	for _, life := range []int{6, 12, 27} {
		in := triggerWardPrompt(t, life, ixionSaga(), ixionLabel)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != paysWard {
			t.Errorf("at %d life chose %q, want the ward paid: the chapter exiles the opposing commander", life, got)
		}
	}
	in := triggerWardPrompt(t, 2, ixionSaga(), ixionLabel)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != leavesIt {
		t.Errorf("at 2 life chose %q; the last life is never paid", got)
	}
	in = triggerWardPrompt(t, 6, ixionSaga(), ixionLabel)
	if got := chose(t, in, decide(t, off, in)); got != leavesIt {
		t.Errorf("with WardPaysForHarm off chose %q; the test shows no difference", got)
	}
}

// Seeds 17511306 and 17511309: a tap and a goad trigger picked Valgavoth and
// then declined the 2 life. The pick goes at Valgavoth exactly when the
// confirm would pay, at every life; the exile trigger agrees as well.
func TestATriggersPickAgreesWithItsWardConfirm(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source protocol.CardView
		label  string
	}{
		{"a tap", winderCard(), winderTap},
		{"an exile", ixionSaga(), ixionLabel},
	} {
		answers := map[bool]int{}
		for _, life := range []int{3, 4, 6, 8, 12, 20, 27, 40} {
			confirm := triggerWardPrompt(t, life, tc.source, tc.label)
			pays := chose(t, confirm, decide(t, heuristic.New(), confirm)) == paysWard
			answers[pays]++
			pick := triggerWardPick(t, life, tc.source, tc.label)
			if got := chose(t, pick, decide(t, heuristic.New(), pick)); (got == "at Valgavoth") != pays {
				t.Errorf("%s at %d life: picked %q, but pays the ward: %v", tc.name, life, got, pays)
			}
		}
		if tc.name == "a tap" && len(answers) != 2 {
			t.Errorf("%s: one answer at every life: %v", tc.name, answers)
		}
	}
}

// With CastReadsWardAnswer off the tap still goes at Valgavoth, the bigger
// body, at a life where the confirm then declines.
func TestATriggersPickIgnoresTheConfirmWithTheSwitchOff(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.CastReadsWardAnswer = false })
	for _, life := range []int{3, 4, 6, 8, 12, 20, 27, 40} {
		confirm := triggerWardPrompt(t, life, winderCard(), winderTap)
		if chose(t, confirm, decide(t, heuristic.New(), confirm)) == paysWard {
			continue
		}
		pick := triggerWardPick(t, life, winderCard(), winderTap)
		if got := chose(t, pick, decide(t, off, pick)); got != "at Valgavoth" {
			t.Errorf("at %d life with the switch off picked %q; the test shows no difference", life, got)
		}
		return
	}
	t.Fatal("the confirm pays at every life: no window to compare")
}
