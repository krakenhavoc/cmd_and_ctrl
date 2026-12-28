package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// bounce_trigger_own_test.go pins Config.BounceTriggerSparesOwn (#9585,
// bounce_trigger_own.go): a bounce trigger that must take one of the
// bot's own permanents takes the one it costs least to have back. The
// real-engine Man-o'-War and Mist Raven positions are in botarena.

func bouncePolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.BounceTriggerSparesOwn = on
	return heuristic.NewWithConfig(c)
}

func manOWarKey(src string) string {
	return src + "|triggered|0|Man-o'-War — return target creature to its owner's hand|step0"
}

// A token returned to hand is gone (CR 111.7, 704.5d), so a 4/4 Beast
// token costs more than a one-mana Elf's recast. Off, the two tie at
// OwnPermanentTarget and the first offered, the token, goes.
func TestABounceTriggerKeepsTheBotsToken(t *testing.T) {
	jelly := creature(cardID(1), 0, "Man-o'-War", 2, 2, func(c *protocol.CardView) { c.ManaCost = "{2}{U}" })
	beast := creatureToken(2, "Beast", 4, 4)
	elf := creature(cardID(3), 0, "Llanowar Elves", 1, 1, func(c *protocol.CardView) { c.ManaCost = "{G}" })
	in := input(0, pickView([]protocol.PlayerView{newSeat(0), newSeat(1)}, jelly.InstanceID, manOWarKey(jelly.InstanceID), 1, jelly, beast, elf),
		choiceMove(t, 0, "pick", "the Beast token", map[string]any{"target": cardTarget(beast.InstanceID)}),
		choiceMove(t, 0, "pick", "the Elves", map[string]any{"target": cardTarget(elf.InstanceID)}),
	)
	if got := chose(t, in, decide(t, bouncePolicy(true), in)); got != "the Elves" {
		t.Errorf("chose %q, want the Elves, whose recast costs least", got)
	}
	if got := chose(t, in, decide(t, bouncePolicy(false), in)); got != "the Beast token" {
		t.Errorf("switch off chose %q, want the tie's first pick; the test no longer shows the difference", got)
	}
}

// Kor Skyfisher's "return a permanent you control" is printed to be aimed
// at the bot's own, so its label is no bounce loss.
func TestABounceLabelReadsOnlyARemoval(t *testing.T) {
	src := creature(cardID(1), 0, "Kor Skyfisher", 2, 3)
	elf := creature(cardID(2), 0, "Llanowar Elves", 1, 1)
	key := src.InstanceID + "|triggered|0|Kor Skyfisher — return target permanent you control to its owner's hand|step0"
	v := pickView([]protocol.PlayerView{newSeat(0), newSeat(1)}, src.InstanceID, key, 1, src, elf)
	m := choiceMove(t, 0, "pick", "Elves", map[string]any{"target": cardTarget(elf.InstanceID)})
	if on, off := valueOf(t, bouncePolicy(true), v, 0, m), valueOf(t, bouncePolicy(false), v, 0, m); on != off {
		t.Errorf("Kor Skyfisher's pick is %.2f with the switch, %.2f without; want no change", on, off)
	}
}
