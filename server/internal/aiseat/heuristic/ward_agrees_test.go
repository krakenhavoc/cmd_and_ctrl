package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_agrees_test.go is #9414: Kenrith's Transformation cast at Valgavoth,
// Harrower of Souls ("Ward—Pay 2 life") on 6 life, and then let go.

const (
	paysWard  = "Pay 2 life"
	leavesIt  = "Let it be countered"
	elkCast   = "Cast it targeting Valgavoth"
	spineName = "Spine of Ish Sah"
)

func wardedValgavoth() protocol.CardView {
	return creature(cardID(1), 1, "Valgavoth, Harrower of Souls", 5, 5, commander(), func(c *protocol.CardView) {
		c.ManaCost = "{2}{B}{R}"
		c.Abilities = []string{"flying", "ward"}
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Ward—Pay 2 life"}}
	})
}

// transformation is an Aura as the catalog's Kenrith's Transformation reads:
// it declares nothing, or `purpose`.
func transformation(purpose string) protocol.CardView {
	c := spell(cardID(9), 0, "Kenrith's Transformation", "{1}{G}")
	c.TypeLine = "Enchantment — Aura"
	if purpose != "" {
		c.Purpose = &protocol.PurposeView{Aura: purpose}
	}
	return c
}

// wardPrompt asks the bot on `life` to pay for its item at Valgavoth.
func wardPrompt(t *testing.T, life int, item protocol.StackItemView, opts ...viewOpt) aiseat.Input {
	t.Helper()
	valg := wardedValgavoth()
	item.ID, item.Controller = "item", seatID(0).String()
	item.Targets = []protocol.TargetRefView{{Kind: "card", ID: valg.InstanceID}}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withLife(40)), newSeat(2, withLife(28))},
		withBattlefield(valg), withStackItems(item), withTurn(9, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "ward", Kind: "confirm", Chooser: seatID(0).String(), Source: valg.InstanceID,
			Reason: "Ward — pay 2 life, or it is countered", AcceptLabel: paysWard, DeclineLabel: leavesIt, LifeCost: 2,
		}))
	for _, o := range opts {
		o(&v)
	}
	pay := choiceMove(t, 0, "ward", paysWard, map[string]any{"apply": true})
	pay.Cost = &legal.MoveCost{Life: 2}
	return input(0, v, pay, choiceMove(t, 0, "ward", leavesIt, map[string]any{"apply": false}))
}

func spellPrompt(t *testing.T, life int, card protocol.CardView) aiseat.Input {
	return wardPrompt(t, life, protocol.StackItemView{Kind: "spell", SourceCardID: card.InstanceID}, withStack(card))
}

// spinePrompt is Spine of Ish Sah's own trigger, destroying `kinds`.
func spinePrompt(t *testing.T, life int, kinds string) aiseat.Input {
	spine := creature(cardID(8), 0, spineName, 0, 0, func(c *protocol.CardView) {
		c.TypeLine = "Artifact"
		c.Purpose = &protocol.PurposeView{EntersDestroys: kinds}
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Destroy target permanent", Enters: true}}
	})
	return wardPrompt(t, life, protocol.StackItemView{
		Kind: "triggered", SourceCardID: spine.InstanceID, Label: spineName + " — destroy target permanent",
	}, func(v *protocol.GameView) { v.Battlefield.Cards = append(v.Battlefield.Cards, spine) })
}

func TestAWardOnItsOwnAuraOrEntersTriggerIsPaid(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.WardPaysForHarm = false })
	for name, tc := range map[string]struct {
		in   aiseat.Input
		pays bool
	}{
		"an Aura at 6":                  {spellPrompt(t, 6, transformation("")), true},
		"a declared harmful Aura":       {spellPrompt(t, 6, transformation("harm")), true},
		"a buff":                        {spellPrompt(t, 6, transformation("benefit")), false},
		"the last life":                 {spellPrompt(t, 2, transformation("")), false},
		"an enters trigger at 6":        {spinePrompt(t, 6, "artifact,creature"), true},
		"an enters trigger's last life": {spinePrompt(t, 2, "artifact,creature"), false},
		"one that can't destroy it":     {spinePrompt(t, 6, "artifact"), false},
	} {
		t.Run(name, func(t *testing.T) {
			if got := chose(t, tc.in, decide(t, heuristic.New(), tc.in)); (got == paysWard) != tc.pays {
				t.Errorf("chose %q, want it paid: %v", got, tc.pays)
			}
			if got := chose(t, tc.in, decide(t, off, tc.in)); got != leavesIt {
				t.Errorf("with the switch off chose %q; the test shows no difference", got)
			}
		})
	}
}

// The cast is worth making exactly when the bot would pay the ward it meets.
func TestACastAtALifeWardAgreesWithItsAnswer(t *testing.T) {
	kill := spell(cardID(9), 0, "Infernal Grasp", "{1}{B}")
	kill.TypeLine = "Sorcery" // an instant is held for other reasons
	kill.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	for name, card := range map[string]protocol.CardView{
		"an Aura": transformation(""), "removal": kill, "a bounce": spell(cardID(9), 0, "Unsummon", "{U}"),
	} {
		answers := map[bool]int{}
		for _, life := range []int{2, 3, 4, 6, 8, 12, 20, 40} {
			prompt := spellPrompt(t, life, card)
			pays := chose(t, prompt, decide(t, heuristic.New(), prompt)) == paysWard
			answers[pays]++
			in := handTable(card, []protocol.CardView{wardedValgavoth()},
				withMana(castMove(t, 0, card.InstanceID, elkCast, cardTarget(cardID(1))), card.ManaCost), onStep("precombat_main"))
			in.View.Seats[0].Life = life
			if got := chose(t, in, decide(t, heuristic.New(), in)); (got == elkCast) != pays {
				t.Errorf("%s at %d life: chose %q, but pays the ward: %v", name, life, got, pays)
			}
		}
		if len(answers) != 2 {
			t.Errorf("%s: one answer at every life: %v", name, answers)
		}
	}
	// Off, the bounce is cast at 6 life and then let go.
	bounce := spell(cardID(9), 0, "Unsummon", "{U}")
	in := handTable(bounce, []protocol.CardView{wardedValgavoth()},
		withMana(castMove(t, 0, bounce.InstanceID, elkCast, cardTarget(cardID(1))), "{U}"), onStep("precombat_main"))
	in.View.Seats[0].Life = 6
	off := withConfig(func(c *heuristic.Config) { c.CastReadsWardAnswer = false })
	if got := chose(t, in, decide(t, off, in)); got != elkCast {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
}
