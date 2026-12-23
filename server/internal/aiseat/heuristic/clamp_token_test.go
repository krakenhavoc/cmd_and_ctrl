package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clamp_token_test.go — #7364, judged35 (judged-8ed14473-2798-s2): a
// token Skullclamp kills is charged at most a one-mana creature card.

// thopterBoard is the window's shape: the clamp on a big creature it does
// not kill, a 2/2 card, and flying 1/1 Thopter tokens it would kill.
func thopterBoard() protocol.GameView {
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(
			creature(cardID(1), 0, "Wurmcoil Engine", 6, 6),
			creature(cardID(2), 0, "Burnished Hart", 2, 2),
			asToken(creature(cardID(4), 0, "Thopter", 1, 1, keywords("flying"))),
			asToken(creature(cardID(5), 0, "Thopter", 1, 1, keywords("flying"))),
			skullclamp(cardID(3), 0, attachedToCard(cardID(1))),
			land(cardID(10), 0),
			land(cardID(11), 0),
		))
}

func TestClampKillsAFlyingThopterTokenForTheDraws(t *testing.T) {
	kill := clampMove(t, cardID(3), cardID(4), "Thopter")
	hart := clampMove(t, cardID(3), cardID(2), "Burnished Hart")
	in := input(0, thopterBoard(), passMove(0), hart, kill)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != kill.Label {
		t.Errorf("the bot chose %q, want the clamp on the Thopter it kills for two cards", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.ClampCapsTokens = false })
	if got := chose(t, in, decide(t, off, in)); got == kill.Label {
		t.Errorf("with the switch off the bot still clamped the Thopter: the test does not pin the token's body charge")
	}
}

// A card keeps ClampReplacementLoss's own cap: the switch reads tokens only.
func TestClampTokenCapLeavesACardAlone(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(
			creature(cardID(2), 0, "Pteramander", 1, 1, keywords("flying")),
			skullclamp(cardID(3), 0),
			land(cardID(10), 0),
		))
	kill := clampMove(t, cardID(3), cardID(2), "Pteramander")
	in := input(0, v, passMove(0), kill)
	on := chose(t, in, decide(t, heuristic.New(), in))
	off := chose(t, in, decide(t, withConfig(func(c *heuristic.Config) { c.ClampCapsTokens = false }), in))
	if on != off {
		t.Errorf("a nontoken 1/1's pick changed with the token switch: %q on, %q off", on, off)
	}
}
