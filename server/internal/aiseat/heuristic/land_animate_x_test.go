package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_animate_x_test.go is Config.AnimateLandForKill (#6610): a creature
// land sized as an X/X is read by PriceLandAnimation.

const cactusPreserveLabel = "{3}: Until end of turn, this land becomes an X/X green Plant creature with reach, where X is the greatest mana value among your commanders. It's still a land."

// cactusPreserve is an untapped Cactus Preserve of seat 0 with its mana
// ability and its animation row.
func cactusPreserve() protocol.CardView {
	answers := []string{"animate"}
	c := emptyWhenRow(manaLand(cardID(1), 0, "Cactus Preserve", "Land — Desert", "{W|U|B|R|G}"), cactusPreserveLabel, "{3}",
		protocol.PurposeView{Answers: &answers, EmptyWhen: "without_combat"})
	c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W|U|B|R|G}"}}
	return c
}

// judged72's judged-67bf7446-1519-s0 (seed 7272206, round 8): heuristic1
// is on 10 with no untapped creature, and the bot's commander Gonti (5/5
// trample) plus Cactus Preserve as a 5/5 is exactly lethal. The bot cast
// Perception Bobblehead with the mana and swung with Gonti alone.
func TestCactusPreserveCompletesTheKill6610(t *testing.T) {
	gonti := creature(cardID(30), 0, "Gonti, Night Minister", 5, 5, commander(), keywords("trample"))
	gonti.ManaCost = "{2}{U}{B}{B}"
	bobblehead := spell(cardID(40), 0, "Perception Bobblehead", "{3}")
	bobblehead.TypeLine = "Artifact"
	board := func(oppLife int) protocol.GameView {
		bf := append([]protocol.CardView{cactusPreserve(), gonti,
			creature(cardID(50), 1, "Ulalek, Fused Atrocity", 2, 2, tapped())}, manaLands(4, 0, 100)...)
		return newView([]protocol.PlayerView{newSeat(0, withLife(30), withHand(bobblehead)), newSeat(1, withLife(oppLife))},
			withBattlefield(bf...), withTurn(8, 0, "precombat_main"),
			withUpcoming("begin_combat", "declare_attackers", "declare_blockers", "combat_damage", "end_combat", "postcombat_main", "end"))
	}
	animate := activate(t, 0, cardID(1), "Cactus Preserve: "+cactusPreserveLabel, nil)
	cast := castMove(t, 0, cardID(40), "Cast Perception Bobblehead")

	in := input(0, board(10), passMove(0), cast, animate)
	off := withConfig(func(c *heuristic.Config) { c.AnimateLandForKill = false })
	if got := chose(t, in, decide(t, off, in)); got == animate.Label {
		t.Fatalf("switch off: chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != animate.Label {
		t.Errorf("switch on: chose %q, want Cactus Preserve animated for the kill", got)
	}

	// With no commander the Preserve would be a 0/0 (CR 704.5f): it is
	// not animated.
	v := board(10)
	v.Battlefield.Cards[1].IsCommander = false
	in = input(0, v, passMove(0), cast, animate)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == animate.Label {
		t.Errorf("no commander: chose %q, want the Preserve left a land", got)
	}
}

func TestBaselineLeavesAnimateLandForKillOff(t *testing.T) {
	if heuristic.BaselineConfig().AnimateLandForKill {
		t.Error("BaselineConfig reads an X/X creature land; it is the pre-S66 heuristic")
	}
	if !heuristic.DefaultConfig().AnimateLandForKill {
		t.Error("DefaultConfig reads an X/X creature land (#6610)")
	}
}
