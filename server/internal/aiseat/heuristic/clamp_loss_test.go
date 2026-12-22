package heuristic_test

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clamp_loss_test.go — #7243 and #7146: what a clamped creature costs.

// data26, 3-seat 56603 A: Localized Destruction left a 1/1 Human token
// indestructible until end of turn. The clamp onto it is priced as onto
// the plain 1/1 it is again next turn.
func TestClampIgnoresAKeywordThatEndsThisTurn(t *testing.T) {
	board := func(opts ...cardOpt) protocol.GameView {
		return newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(
			creature(cardID(2), 0, "Human", 1, 1, append([]cardOpt{func(c *protocol.CardView) { c.IsToken = true }}, opts...)...),
			skullclamp(cardID(3), 0), land(cardID(10), 0), land(cardID(11), 0)))
	}
	saved := board(withAbilities("indestructible"), func(c *protocol.CardView) { c.TemporaryKeywords = []string{"indestructible"} })
	lasting := board(withAbilities("indestructible"))
	kill := clampMove(t, cardID(3), cardID(2), "Human")
	in := input(0, saved, passMove(0), kill)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != kill.Label {
		t.Errorf("the bot chose %q: the indestructible is gone at end of turn", got)
	}
	on := valueOf(t, heuristic.New(), saved, 1, passMove(0), kill)
	if want := valueOf(t, heuristic.New(), board(), 1, passMove(0), kill); math.Abs(on-want) > 1e-9 {
		t.Errorf("the clamp onto the saved Human is %.2f, onto a plain one %.2f", on, want)
	}
	if v := valueOf(t, heuristic.New(), lasting, 1, passMove(0), kill); v >= on {
		t.Errorf("a keyword that stays is charged: %.2f, not under %.2f", v, on)
	}
	off := withConfig(func(c *heuristic.Config) { c.ClampDropsTemporary = false })
	if got := chose(t, in, decide(t, off, in)); got != passMove(0).Label {
		t.Errorf("with the switch off the bot chose %q, want the old pass", got)
	}
}
