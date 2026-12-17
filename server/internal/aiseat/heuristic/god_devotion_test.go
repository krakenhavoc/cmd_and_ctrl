package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// god_devotion_test.go is #6659's God slice (Config.PriceGodDevotion):
// a God below its devotion is cast as the enchantment it enters as.

func heliod() protocol.CardView {
	c := creature(cardID(2), 0, "Heliod, Sun-Crowned", 5, 5, withCost("{2}{W}"), keywords("indestructible"))
	c.TypeLine = "Legendary Enchantment Creature — God"
	c.Purpose = &protocol.PurposeView{CreatureAtDevotion: &protocol.DevotionGateView{Colors: "W", Threshold: 5}}
	return c
}

// With no white permanents out, Heliod is no 5/5: a three-mana 3/3
// beside it is the better cast (judged-9cd574ee-398-s3's shape: Adeline
// on curve, not Heliod).
func TestGodBelowDevotionIsNoCreature(t *testing.T) {
	god := heliod()
	bear := creature(cardID(3), 0, "Knight", 3, 3, withCost("{2}{W}"), keywords("vigilance"))
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(god, bear)), newSeat(1, withHandCount(4))},
		withBattlefield(manaLands(3, 0, 100)...),
		withTurn(3, 0, "precombat_main"),
	)
	moves := []legal.Move{passMove(0), castMove(t, 0, god.InstanceID, "Cast Heliod"), castMove(t, 0, bear.InstanceID, "Cast Knight")}
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Knight" {
		t.Errorf("the heuristic chose %q, want the 3/3 over a God that enters as an enchantment", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceGodDevotion = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != "Cast Heliod" {
		t.Errorf("with PriceGodDevotion off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// With four white pips out, Heliod's own makes five: it enters a 5/5.
func TestGodAtDevotionIsACreature(t *testing.T) {
	god := heliod()
	bear := creature(cardID(3), 0, "Knight", 3, 3, withCost("{2}{W}"), keywords("vigilance"))
	board := manaLands(3, 0, 100)
	for i := range 2 {
		board = append(board, creature(cardID(20+i), 0, "Paladin", 2, 2, withCost("{W}{W}")))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(god, bear)), newSeat(1, withHandCount(4))},
		withBattlefield(board...),
		withTurn(3, 0, "precombat_main"),
	)
	moves := []legal.Move{passMove(0), castMove(t, 0, god.InstanceID, "Cast Heliod"), castMove(t, 0, bear.InstanceID, "Cast Knight")}
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Heliod" {
		t.Errorf("the heuristic chose %q, want Heliod, a 5/5 at devotion five", got)
	}
}
