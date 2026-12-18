package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_self_dies_test.go pins the self_dies half of
// Config.PriceSweepDrains (#6712): a sweep that kills an opponent's
// Kokusho, the Evening Star pays for the 5 its death drains, and is
// refused when that is the bot's whole life (judged-6308e646-2362-s1).

// kokushoWindow is the bot's own main phase at `life`, Day of Judgment in
// hand with four Plains up, and three Bears a seat in front of it; seat 1
// also has Kokusho.
func kokushoWindow(t *testing.T, life int) (on, off string) {
	t.Helper()
	wipe := sorcery(cardID(1), 0, "Day of Judgment", "{2}{W}{W}", nil)
	wipe.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}}
	var bf []protocol.CardView
	for i := 0; i < 4; i++ {
		bf = append(bf, manaLand(cardID(20+i), 0, "Plains", "Basic Land — Plains", "{W}"))
	}
	n := 0
	for seat := 1; seat <= 3; seat++ {
		for i := 0; i < 3; i++ {
			bf = append(bf, creature(cardID(40+n), seat, "Bear", 2, 2))
			n++
		}
	}
	koku := creature(cardID(60), 1, "Kokusho, the Evening Star", 5, 5)
	koku.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Each opponent loses 5 life, you gain that much", Dies: true,
		Purpose: &protocol.PurposeView{Fires: "self_dies", LoseLifeEachOpponent: 5}}}
	bf = append(bf, koku)
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(wipe), withLife(life)), newSeat(1, withHandCount(1)), newSeat(2, withHandCount(1)), newSeat(3, withHandCount(1)),
	}, withBattlefield(bf...), withTurn(8, 0, "precombat_main"))
	in := input(0, v, passMove(0), castMove(t, 0, wipe.InstanceID, "Cast Day of Judgment"))
	cfg := heuristic.DefaultConfig()
	cfg.PriceSweepDrains = false
	return chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// At 5 life Kokusho's death is the bot's: the wipe is refused.
func TestAWipeIntoKokushoAtItsDrainIsRefused(t *testing.T) {
	on, off := kokushoWindow(t, 5)
	if on != "Pass priority" {
		t.Errorf("at 5 life into Kokusho: chose %q, want the wipe refused", on)
	}
	if off != "Cast Day of Judgment" {
		t.Errorf("switch off chose %q; the test no longer shows the difference", off)
	}
}

// At 30 life the 5 is a price, not a death: the wipe is still cast.
func TestAWipeIntoKokushoAtHighLifeIsCast(t *testing.T) {
	if on, _ := kokushoWindow(t, 30); on != "Cast Day of Judgment" {
		t.Errorf("at 30 life: chose %q, want the wipe", on)
	}
}
