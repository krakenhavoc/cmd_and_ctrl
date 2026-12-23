package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// equip_creature_test.go: #3615 judged37 (judged-101c2ead-1851-s3). An
// animated Skullclamp, a 1/1 artifact creature, is offered its equip
// onto Ledger Shredder (a 4/6) and onto Cloud of Faeries (a 1/1). It
// can't stay on either (CR 301.5c), so passing is right.

// animatedClampBoard is the window cut down: the bot's empty hand,
// Ledger Shredder, Cloud of Faeries and a Skullclamp that is a 1/1.
func animatedClampBoard() protocol.GameView {
	clamp := skullclamp(cardID(3), 0, func(c *protocol.CardView) {
		c.TypeLine, c.Power, c.Toughness = "Artifact Creature — Equipment", 1, 1
	})
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(
			creature(cardID(1), 0, "Ledger Shredder", 4, 6),
			creature(cardID(2), 0, "Cloud of Faeries", 1, 1),
			clamp,
			land(cardID(10), 0),
			land(cardID(11), 0),
		))
}

func TestAnAnimatedEquipmentIsNotEquipped(t *testing.T) {
	onShredder := clampMove(t, cardID(3), cardID(1), "Ledger Shredder")
	onCloud := clampMove(t, cardID(3), cardID(2), "Cloud of Faeries")
	in := input(0, animatedClampBoard(), passMove(0), onShredder, onCloud)
	off := withConfig(func(c *heuristic.Config) { c.IdleEquipWhileCreature = false })
	if got := chose(t, in, decide(t, off, in)); got == passMove(0).Label {
		t.Fatalf("with IdleEquipWhileCreature off the bot passed: the test shows nothing")
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("the Skullclamp is a creature and falls off whatever it equips; the bot chose %q, want a pass", got)
	}
}

// An Equipment that is not a creature keeps its price: the clamp onto
// the 1/1 still draws two.
func TestAnEquipmentThatIsNotACreatureStillEquips(t *testing.T) {
	v := animatedClampBoard()
	for i := range v.Battlefield.Cards {
		if v.Battlefield.Cards[i].Name == "Skullclamp" {
			v.Battlefield.Cards[i].TypeLine, v.Battlefield.Cards[i].Power, v.Battlefield.Cards[i].Toughness = "Artifact — Equipment", 0, 0
		}
	}
	onCloud := clampMove(t, cardID(3), cardID(2), "Cloud of Faeries")
	in := input(0, v, passMove(0), onCloud)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != onCloud.Label {
		t.Errorf("an unanimated Skullclamp onto a 1/1 draws two; the bot chose %q", got)
	}
}
