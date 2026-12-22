package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// taxed_kill_hold_test.go pins #7210's Config.HoldTaxedKillMana
// (taxed_kill_hold.go).

func taxedKillPolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.HoldTaxedKillMana = on
	return heuristic.NewWithConfig(cfg)
}

// otcEngine is an artifact of the bot's with a {4} activation, standing
// in for 211001's Sunhome and Olivia's counters: a mana sink the bot
// takes before combat whenever it clears the bar.
func otcEngine(id string) protocol.CardView {
	c := artifactCard(id, "Engine", "{3}")
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "{4}, {T}: Draw a card."}}
	return c
}

// 211001 round 17 at a readable size: heads-up against group hug on 20
// behind Propaganda ({2} a creature), no blockers. Four 6/6s kill it, and
// eight Forests pay the tax for all four. A {4} activation before combat
// leaves {4}, two attackers, 12 damage: no kill. With the switch the bot
// goes to combat; off, it spends the mana first. With twelve Forests the
// activation leaves the {8} the swing needs and is made either way.
func TestTheBotKeepsTheManaATaxedKillNeeds(t *testing.T) {
	view := func(forests int) protocol.GameView {
		bf := append(finisherForests(forests, 40), beasts(4, 10)...)
		bf = append(bf, otcEngine(cardID(1)), propaganda(cardID(30), 1))
		return newView([]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withLife(20))},
			withBattlefield(bf...), withTurn(17, 0, "precombat_main"))
	}
	moves := []legal.Move{passMove(0), activateMove(t, 0, cardID(1), "{4}, {T}: Draw a card.", &legal.MoveCost{Mana: "{4}"})}

	i, why := decideOn(t, taxedKillPolicy(true), view(8), moves...)
	if i != 0 || !strings.Contains(why, "the attack tax needs") {
		t.Errorf("switch on, eight Forests: chose %d (%s); want the pass to combat, the mana kept for the tax", i, why)
	}
	if i, why := decideOn(t, taxedKillPolicy(false), view(8), moves...); i != 1 {
		t.Errorf("switch off, eight Forests: chose %d (%s); the test no longer shows the difference", i, why)
	}
	if i, why := decideOn(t, taxedKillPolicy(true), view(12), moves...); i != 1 {
		t.Errorf("switch on, twelve Forests: chose %d (%s); {8} is left for the tax, so the activation is made", i, why)
	}
}

// A cast with a row the kill search cannot read is not held by
// DevelopAfterKill (onlyDevelops), so the turn's spend went first. The
// switch holds it as well, and the bot passes to combat.
func TestATaxedKillHoldsACastDevelopAfterKillLetsThrough(t *testing.T) {
	drawer := handCreature(cardID(2), 0, "{4}{G}")
	drawer.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "{T}: Draw a card."}}
	bf := append(finisherForests(8, 40), beasts(4, 10)...)
	bf = append(bf, propaganda(cardID(30), 1))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30), withHand(drawer)), newSeat(1, withLife(20))},
		withBattlefield(bf...), withTurn(17, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(2), "Cast Hand Creature")}

	if i, why := decideOn(t, taxedKillPolicy(true), v, moves...); i != 0 || !strings.Contains(why, "the attack tax needs") {
		t.Errorf("switch on: chose %d (%s); want the pass to combat, the mana kept for the tax", i, why)
	}
	if i, why := decideOn(t, taxedKillPolicy(false), v, moves...); i != 1 {
		t.Errorf("switch off: chose %d (%s); the test no longer shows the difference", i, why)
	}
}
