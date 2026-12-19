package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_tax_relief_test.go is #6767's Config.PriceAttackTaxRelief.

func propaganda(id string, controller int) protocol.CardView {
	return enchantment(id, controller, "Propaganda", "{2}{U}", func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "static",
			Label: "Creatures can't attack you unless their controller pays {2} for each creature they control that's attacking you."}}
	})
}

// judged-d7c8e7e3-2292-s1's shape: the bot's three 2/2 Soldiers and a
// 3/3 Elephant sit behind an opponent's Propaganda, beside that
// opponent's 2/1 Ninja. Removing the tax frees four attacks; the Ninja
// is a small body.
func TestRemovalTakesTheAttackTaxOverASmallBody(t *testing.T) {
	kill := spell(cardID(1), 0, "Anguished Unmaking", "{1}{W}{B}")
	ninja := creature(cardID(31), 1, "Moon-Circuit Hacker", 2, 1, sick(), func(c *protocol.CardView) {
		c.TypeLine = "Enchantment Creature — Human Ninja"
		c.ManaCost = "{1}{U}"
	})
	bf := append(lands(3), propaganda(cardID(30), 1), ninja,
		creature(cardID(40), 0, "Soldier", 2, 2), creature(cardID(41), 0, "Soldier", 2, 2),
		creature(cardID(42), 0, "Soldier", 2, 2), creature(cardID(43), 0, "Elephant", 3, 3))
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(kill)), newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3)),
	}, withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	in := input(0, v, passMove(0),
		castMove(t, 0, kill.InstanceID, "Cast Anguished Unmaking targeting Propaganda", cardTarget(cardID(30))),
		castMove(t, 0, kill.InstanceID, "Cast Anguished Unmaking targeting Moon-Circuit Hacker", cardTarget(cardID(31))))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Anguished Unmaking targeting Propaganda" {
		t.Errorf("chose %q, want Propaganda, which taxes four attackers", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceAttackTaxRelief = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got == "Cast Anguished Unmaking targeting Propaganda" {
		t.Errorf("switch off chose %q; the test no longer shows the difference", got)
	}
}

// With nothing of the bot's that could attack, the tax stops nothing
// and Propaganda keeps its bare price.
func TestAnAttackTaxStopsNothingWithoutAttackers(t *testing.T) {
	kill := spell(cardID(1), 0, "Anguished Unmaking", "{1}{W}{B}")
	wall := creature(cardID(40), 0, "Wall of Omens", 0, 4, keywords("defender"))
	ninja := creature(cardID(31), 1, "Moon-Circuit Hacker", 2, 1, sick(), func(c *protocol.CardView) {
		c.TypeLine = "Enchantment Creature — Human Ninja"
		c.ManaCost = "{1}{U}"
	})
	bf := append(lands(3), propaganda(cardID(30), 1), ninja, wall)
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(kill)), newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3)),
	}, withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	in := input(0, v, passMove(0),
		castMove(t, 0, kill.InstanceID, "Cast Anguished Unmaking targeting Propaganda", cardTarget(cardID(30))),
		castMove(t, 0, kill.InstanceID, "Cast Anguished Unmaking targeting Moon-Circuit Hacker", cardTarget(cardID(31))))
	on := chose(t, in, decide(t, heuristic.New(), in))
	cfg := heuristic.DefaultConfig()
	cfg.PriceAttackTaxRelief = false
	if off := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); on != off {
		t.Errorf("with only a defender the switch changed the pick: %q on, %q off", on, off)
	}
}
