package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// one_draw_win_test.go pins Config.OneDrawFromLoop's removal pick (#8587):
// the bot has seen Exquisite Blood in the hand of the seat beside whose
// lone Sanguine Bond it sits, and spends Anguished Unmaking on the Bond,
// not on another seat's 4/4.

func oneDrawWindow(t *testing.T, seen bool) (on, off string) {
	t.Helper()
	kill := spell(cardID(1), 0, "Anguished Unmaking", "{1}{W}{B}")
	bond := enchantment(cardID(30), 1, "Sanguine Bond", "{3}{B}{B}")
	bond.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Target opponent loses that much life",
		Purpose: &protocol.PurposeView{Fires: "life_gain", LoseLifeThatMuch: true}}}
	blood := enchantment(cardID(50), 1, "Exquisite Blood", "{4}{B}")
	blood.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "You gain that much life",
		Purpose: &protocol.PurposeView{Fires: "opponent_loses_life", GainLifeThatMuch: true}}}
	blood.KnownByYou = seen
	beast := creature(cardID(31), 2, "Ravenous Beast", 4, 4)
	bf := append(lands(3), bond, beast)
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(kill)), newSeat(1, withHand(blood, protocol.CardView{InstanceID: cardID(51)}, protocol.CardView{InstanceID: cardID(52)})),
		newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3)),
	}, withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	in := input(0, v, passMove(0),
		castMove(t, 0, kill.InstanceID, "Cast Anguished Unmaking targeting Sanguine Bond", cardTarget(cardID(30))),
		castMove(t, 0, kill.InstanceID, "Cast Anguished Unmaking targeting Ravenous Beast", cardTarget(cardID(31))))
	cfg := heuristic.DefaultConfig()
	cfg.OneDrawFromLoop = false
	return chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func TestRemovalTakesALoneBondWhosePartnerIsSeenInHand(t *testing.T) {
	on, off := oneDrawWindow(t, true)
	if on != "Cast Anguished Unmaking targeting Sanguine Bond" {
		t.Errorf("Exquisite Blood seen in hand: chose %q, want the Bond", on)
	}
	if off == on {
		t.Errorf("switch off chose %q too; the test no longer shows the difference", off)
	}
}

// Unseen, the same Blood is one card of a hand the bot cannot read: the
// Bond keeps its board price, and the same hand reads the same either way.
func TestRemovalReadsNoUnseenPartner(t *testing.T) {
	on, off := oneDrawWindow(t, false)
	if on != off {
		t.Errorf("an unseen Blood moved the pick from %q to %q", off, on)
	}
	if on == "Cast Anguished Unmaking targeting Sanguine Bond" {
		t.Errorf("an unseen Blood: chose %q, want the 4/4", on)
	}
}
