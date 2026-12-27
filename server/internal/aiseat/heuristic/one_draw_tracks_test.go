package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// one_draw_tracks_test.go pins Config.OneDrawFromTrackLethal's removal
// pick (#8923): the bot at 40 has taken 17 from seat 1's 3/3 commander,
// one Giant Growth from 21, beside seat 2's bigger body that is no threat
// to it.

func oneDrawTrackWindow(t *testing.T, cmdrDamage int, hand ...protocol.CardView) (on, off string) {
	t.Helper()
	kill := spell(cardID(1), 0, "Murder", "{1}{B}{B}")
	elf := creature(cardID(30), 1, "Elf Commander", 3, 3)
	elf.IsCommander = true
	elf.TypeLine = "Legendary Creature — Elf"
	elf.Colors = []string{"G"}
	giant := creature(cardID(40), 2, "Hill Giant", 6, 6)
	bf := append(lands(3), elf, giant)
	b := withHandCount(5)
	if len(hand) > 0 {
		b = withHand(hand...)
	}
	dmg := func(p *protocol.PlayerView) { p.CommanderDamage = map[string]int{cardID(30): cmdrDamage} }
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(kill), withLife(40), dmg), newSeat(1, b),
		newSeat(2, withHandCount(5)), newSeat(3, withHandCount(5)),
	}, withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	in := input(0, v, passMove(0),
		castMove(t, 0, kill.InstanceID, "Cast Murder targeting Elf Commander", cardTarget(cardID(30))),
		castMove(t, 0, kill.InstanceID, "Cast Murder targeting Hill Giant", cardTarget(cardID(40))))
	cfg := heuristic.DefaultConfig()
	cfg.OneDrawFromTrackLethal = false
	return chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func growth(id string, seat int, known bool) protocol.CardView {
	g := spell(id, seat, "Giant Growth", "{G}")
	tg := []protocol.TargetPurposeView{{Pump: &protocol.PumpView{Power: 3, Toughness: 3}}}
	g.Purpose = &protocol.PurposeView{Targets: &tg}
	g.KnownByYou = known
	return g
}

// A seen Giant Growth: 17 + 3 + 3 is 23, so the commander goes.
func TestRemovalTakesTheCommanderOnePumpFromCommanderDamage(t *testing.T) {
	on, off := oneDrawTrackWindow(t, 17, growth(cardID(50), 1, true),
		protocol.CardView{InstanceID: cardID(51)}, protocol.CardView{InstanceID: cardID(52)})
	if on != "Cast Murder targeting Elf Commander" {
		t.Errorf("a seen Giant Growth, 1 short of 21: chose %q, want the commander", on)
	}
	if off == on {
		t.Errorf("switch off chose %q too; the test no longer shows the difference", off)
	}
}

// Unseen, the same Growth moves nothing.
func TestCommanderTrackReadsNoUnseenPump(t *testing.T) {
	leaky, _ := oneDrawTrackWindow(t, 17, growth(cardID(50), 1, false),
		protocol.CardView{InstanceID: cardID(51)}, protocol.CardView{InstanceID: cardID(52)},
		protocol.CardView{InstanceID: cardID(53)}, protocol.CardView{InstanceID: cardID(54)})
	clean, _ := oneDrawTrackWindow(t, 17)
	if leaky != clean {
		t.Errorf("an unseen Giant Growth moved the pick from %q to %q", clean, leaky)
	}
}
