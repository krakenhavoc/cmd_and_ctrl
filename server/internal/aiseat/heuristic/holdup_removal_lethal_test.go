package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// holdup_removal_lethal_test.go is #10400, judged162's window (seed 16260003,
// round 9): held removal whose pick makes an opponent's attack lethal is
// worth the shield's lethal term in HoldUpMana. dsc-jump-scare on 6 life
// tapped out for a third Zimone cast over Beast Within's mana, and the
// Avatar and the Sunwing's 6 killed it that round.

// lethalHoldTable is the bot's own main phase on five Swamps and no
// creature, at life, with Infernal Grasp held and a five-mana draw-four
// enchantment that would tap it out (+6.10, over half the Grasp's +10.00
// before this change). The opponent has a 4/2 and a 2/3 flier, and
// extra more power on 1/1s.
func lethalHoldTable(t *testing.T, life, extra int) aiseat.Input {
	t.Helper()
	avatar := creature(cardID(1), 1, "Avatar", 4, 2)
	sunwing := creature(cardID(2), 1, "Sunwing", 2, 3, keywords("flying"))
	grasp := spell(cardID(20), 0, "Infernal Grasp", "{1}{B}")
	grasp.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	engine := spell(cardID(21), 0, "Engine", "{4}{B}")
	engine.TypeLine = "Enchantment"
	engine.Purpose = &protocol.PurposeView{Draws: 4}
	bf := []protocol.CardView{avatar, sunwing}
	for i := 0; i < extra; i++ {
		bf = append(bf, creature(cardID(40+i), 1, "Goblin", 1, 1))
	}
	for i := 0; i < 5; i++ {
		bf = append(bf, manaLand(cardID(100+i), 0, "Swamp", "Basic Land — Swamp", "{B}"))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(life), withHand(grasp, engine)), newSeat(1, withHandCount(2)), newSeat(2, withHandCount(2))},
		withBattlefield(bf...),
		withTurn(9, 0, "precombat_main"),
	)
	return input(0, v, passMove(0),
		castMove(t, 0, cardID(20), "Grasp Avatar", cardTarget(avatar.InstanceID)),
		castMove(t, 0, cardID(20), "Grasp Sunwing", cardTarget(sunwing.InstanceID)),
		castMove(t, 0, cardID(21), "Cast Engine"))
}

// On 6 life the Avatar and the Sunwing are lethal, and the Grasp at the
// Avatar leaves 2: its mana stays open.
func TestHeldRemovalThatBreaksALethalAttackKeepsItsMana(t *testing.T) {
	in := lethalHoldTable(t, 6, 0)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("on 6 life facing 6: chose %q (%q), want Infernal Grasp's mana kept", got, d.Reason)
	}
}

// On 30 life nothing is lethal: the enchantment is cast.
func TestHeldRemovalAtHighLifeLetsTheCastGo(t *testing.T) {
	in := lethalHoldTable(t, 30, 0)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Engine" {
		t.Errorf("on 30 life: chose %q (%q), want the enchantment cast", got, d.Reason)
	}
}

// On 6 life facing 10, the Grasp at the Avatar still leaves 6: it breaks
// nothing, so it has no lethal term and the enchantment is cast.
func TestHeldRemovalThatCantBreakTheAttackLetsTheCastGo(t *testing.T) {
	in := lethalHoldTable(t, 6, 4)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Engine" {
		t.Errorf("on 6 life facing 10: chose %q (%q), want the enchantment cast", got, d.Reason)
	}
}
