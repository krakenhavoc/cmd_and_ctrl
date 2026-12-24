package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clamp_body_test.go — #7146: what the creature a clamp kills costs.

// clampChoice is a window with one clamp move per creature named, in the
// order given.
func clampChoice(t *testing.T, step string, hand []protocol.CardView, hosts ...protocol.CardView) aiseat.Input {
	t.Helper()
	cards := append([]protocol.CardView{skullclamp(cardID(50), 0), land(cardID(60), 0), land(cardID(61), 0)}, hosts...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withBattlefield(cards...))
	v.Turn.Step = step
	in := input(0, v, passMove(0))
	for _, h := range hosts {
		in.Moves = append(in.Moves, clampMove(t, cardID(50), h.InstanceID, h.Name))
	}
	return in
}

func wantClamp(t *testing.T, in aiseat.Input, off func(*heuristic.Config), on, without string) {
	t.Helper()
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != on {
		t.Errorf("the bot chose %q, want %q", got, on)
	}
	if got := chose(t, in, decide(t, withConfig(off), in)); got != without {
		t.Errorf("with the switch off the bot chose %q, want %q", got, without)
	}
}

func clampOn(name string) string { return clampEquip + " targeting " + name }

// judged-7b5279b7-1257-s0: Cloud of Faeries' second mana bought a trigger
// that is spent, so after combat its body goes for two cards.
func TestClampChargesABodyByItsSize(t *testing.T) {
	cloud := creature(cardID(1), 0, "Cloud", 1, 1, withCost("{1}{U}"), withAbilities("flying"), tapped())
	cloud.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Untap up to two lands"}}
	in := clampChoice(t, "postcombat_main", nil, cloud)
	wantClamp(t, in, func(c *heuristic.Config) { c.ClampBodyBySize = false }, clampOn("Cloud"), passMove(0).Label)

	// Three power is three mana's worth: an Ogre is not thrown away.
	in = clampChoice(t, "postcombat_main", nil, creature(cardID(1), 0, "Ogre", 3, 1, withCost("{2}{R}"), withAbilities("flying")))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("the bot chose %q for a 3/1 flier", got)
	}
}
