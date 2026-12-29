package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// predation_drains_test.go pins #10170 (judged142, seed 14210300, round 8,
// seq 1641): Ezuri's Predation now declares its sweep, an opponents-only
// damage sweep of 4, so Config.PriceSweepDrains (#6712) charges it the
// opponents' death drains. In the game the bot cast it at 20 life into
// Blood Artist and Syr Konrad with ten more creatures across the table,
// and the deaths drained it out.

// predationWindow is the bot's own main phase at 20 life, Ezuri's
// Predation in hand with eight Forests up. Seat 1 has Blood Artist and Syr
// Konrad, the Grim (their rows as the server sends them), or two vanilla
// creatures in their place when drains is false; seat 2 has eight 1/1
// Thopters; seat 3 has nothing. The bot is the opponent of seat 1 closest
// to dead, so Blood Artist's target drain is aimed at it.
func predationWindow(t *testing.T, drains bool, change func(*heuristic.Config)) string {
	t.Helper()
	wipe := sorcery(cardID(1), 0, "Ezuri's Predation", "{5}{G}{G}{G}", nil)
	wipe.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "damage", Amount: 4, OpponentsOnly: true}}
	var bf []protocol.CardView
	for i := 0; i < 8; i++ {
		bf = append(bf, manaLand(cardID(20+i), 0, "Forest", "Basic Land — Forest", "{G}"))
	}
	artist := creature(cardID(40), 1, "Blood Artist", 0, 1)
	konrad := creature(cardID(41), 1, "Syr Konrad, the Grim", 5, 4)
	if drains {
		artist.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Drain 1",
			Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, LifeGain: 1,
				Targets: &[]protocol.TargetPurposeView{{Slot: 0, LifeLoss: 1}}}}}
		konrad.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to each opponent",
			Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, DeathPayoffOthersOnly: true, DamageEachOpponent: 1}}}
	}
	bf = append(bf, artist, konrad)
	for i := 0; i < 8; i++ {
		bf = append(bf, creature(cardID(50+i), 2, "Thopter", 1, 1))
	}
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(wipe), withLife(20)), newSeat(1, withHandCount(1), withLife(44)),
		newSeat(2, withHandCount(1), withLife(49)), newSeat(3, withHandCount(1), withLife(26)),
	}, withBattlefield(bf...), withTurn(8, 0, "precombat_main"))
	in := input(0, v, passMove(0), castMove(t, 0, wipe.InstanceID, "Cast Ezuri's Predation"))
	cfg := heuristic.DefaultConfig()
	if change != nil {
		change(&cfg)
	}
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// Ten deaths drain 19 of the bot's 20 (Blood Artist 10, Konrad 9), and the
// fights' dead Beasts drain more: the cast is refused.
func TestPredationIntoBloodArtistAndKonradIsRefused(t *testing.T) {
	if got := predationWindow(t, true, nil); got != "Pass priority" {
		t.Errorf("at 20 life into Blood Artist and Syr Konrad: chose %q, want the sweep refused", got)
	}
	off := predationWindow(t, true, func(c *heuristic.Config) { c.PriceSweepDrains = false })
	if off != "Cast Ezuri's Predation" {
		t.Errorf("PriceSweepDrains off chose %q; the test no longer shows the difference", off)
	}
}

// With no drains across the table the same ten kills are worth the cast.
func TestPredationWithNoDrainsIsCast(t *testing.T) {
	if got := predationWindow(t, false, nil); got != "Cast Ezuri's Predation" {
		t.Errorf("with no drains: chose %q, want the sweep", got)
	}
}
