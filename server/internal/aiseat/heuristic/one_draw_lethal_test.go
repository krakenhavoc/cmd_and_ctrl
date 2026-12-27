package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// one_draw_lethal_test.go pins Config.OneDrawFromLethal's removal pick
// (#8587): the bot at 10 faces seat 1's 4/4 and 3/3, one card short of
// killing it, and seat 2's bigger body that is no such threat.

func oneDrawLethalWindow(t *testing.T, life int, hand ...protocol.CardView) (on, off string) {
	t.Helper()
	kill := spell(cardID(1), 0, "Murder", "{1}{B}{B}")
	beast := creature(cardID(30), 1, "Ravenous Beast", 4, 4)
	bear := creature(cardID(31), 1, "Grizzly Bears", 3, 3)
	giant := creature(cardID(40), 2, "Hill Giant", 6, 6)
	bf := append(lands(3), beast, bear, giant)
	b := withHandCount(5)
	if len(hand) > 0 {
		b = withHand(hand...)
	}
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(kill), withLife(life)), newSeat(1, b),
		newSeat(2, withHandCount(5)), newSeat(3, withHandCount(5)),
	}, withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	in := input(0, v, passMove(0),
		castMove(t, 0, kill.InstanceID, "Cast Murder targeting Ravenous Beast", cardTarget(cardID(30))),
		castMove(t, 0, kill.InstanceID, "Cast Murder targeting Hill Giant", cardTarget(cardID(40))))
	cfg := heuristic.DefaultConfig()
	cfg.OneDrawFromLethal = false
	return chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// The bot has seen Lightning Bolt in seat 1's hand: 3 short is lethal
// next turn, and the 4/4 goes, not the bigger 6/6 that is 4 short alone.
func TestRemovalTakesTheCreatureOneCardFromKillingTheBot(t *testing.T) {
	bolt := spell(cardID(50), 1, "Lightning Bolt", "{R}")
	tg := []protocol.TargetPurposeView{{Damage: 3}}
	bolt.Purpose = &protocol.PurposeView{Targets: &tg}
	on, off := oneDrawLethalWindow(t, 10, bolt, protocol.CardView{InstanceID: cardID(51)}, protocol.CardView{InstanceID: cardID(52)})
	if on != "Cast Murder targeting Ravenous Beast" {
		t.Errorf("a seen Bolt, 3 short of lethal: chose %q, want the 4/4", on)
	}
	if off == on {
		t.Errorf("switch off chose %q too; the test no longer shows the difference", off)
	}
}

// Unseen, the same Bolt is one card of a hand the bot cannot read: the
// base rate alone does not outweigh the 6/6, and the hand reads the same
// as a count.
func TestRemovalReadsNoUnseenBolt(t *testing.T) {
	bolt := spell(cardID(50), 1, "Lightning Bolt", "{R}")
	tg := []protocol.TargetPurposeView{{Damage: 3}}
	bolt.Purpose = &protocol.PurposeView{Targets: &tg}
	bolt.KnownByYou = false
	leaky, _ := oneDrawLethalWindow(t, 10, bolt, protocol.CardView{InstanceID: cardID(51)}, protocol.CardView{InstanceID: cardID(52)},
		protocol.CardView{InstanceID: cardID(53)}, protocol.CardView{InstanceID: cardID(54)})
	clean, _ := oneDrawLethalWindow(t, 10)
	if leaky != clean {
		t.Errorf("an unseen Bolt moved the pick from %q to %q", clean, leaky)
	}
}
