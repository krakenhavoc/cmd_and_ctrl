package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_flicker_equipment_test.go is #8372's Config.FlickerChargesEquipment:
// a declared flicker of the bot's own creature costs the Equipment on it.

// swordOfHearthAndHome is the Sword with its combat-damage trigger's
// declared flicker, attached to host.
func swordOfHearthAndHome(id, host string) protocol.CardView {
	flicker := []protocol.TargetPurposeView{{Slot: 0, Flickers: true}}
	return equipment(id, 0, "Sword of Hearth and Home", attachedToCard(host), func(c *protocol.CardView) {
		c.Purpose = &protocol.PurposeView{EquipCost: "{2}"}
		c.AbilityRows = []protocol.AbilityRowView{{
			Kind:    "triggered",
			Label:   "Exile up to one target creature you own, then search your library for a basic land card",
			Purpose: &protocol.PurposeView{Targets: &flicker},
		}}
	})
}

func equippedWith(id, host, name, cost string) protocol.CardView {
	return equipment(id, 0, name, attachedToCard(host), func(c *protocol.CardView) {
		c.Purpose = &protocol.PurposeView{EquipCost: cost}
	})
}

// 1472006 T10, first-strike damage: Aurelia (the bot's commander, 17/12)
// wears Bonesplitter, the Sword, Kaldra Compleat, Embercleave and Loxodon
// Warhammer, and the Sword's trigger asks for up to one creature the bot
// owns. T9's combat-damage trigger offered a Phyrexian Germ token wearing
// Kaldra beside her. Either pick loses the Equipment (and the token);
// declining still fetches the land.
func TestSwordOfHearthAndHomeKeepsItsSuitedUpCreature(t *testing.T) {
	aurelia := creature(cardID(1), 0, "Aurelia, the Law Above", 17, 12, attacking(1), func(c *protocol.CardView) {
		c.IsCommander = true
		c.TypeLine = "Legendary Creature — Angel"
	})
	germ := creature(cardID(2), 0, "Phyrexian Germ", 11, 8, attacking(1), func(c *protocol.CardView) {
		c.IsToken = true
		c.TypeLine = "Creature — Phyrexian Germ"
	})
	sword := swordOfHearthAndHome(cardID(10), aurelia.InstanceID)
	pt := protocol.LegalTargetsView{Max: 1}
	for _, tc := range []struct {
		name  string
		board []protocol.CardView
		cands []protocol.CardView
		off   string
	}{
		{"the commander wearing five Equipment", []protocol.CardView{aurelia, sword,
			equippedWith(cardID(11), aurelia.InstanceID, "Bonesplitter", "{1}"),
			equippedWith(cardID(12), aurelia.InstanceID, "Kaldra Compleat", "{7}"),
			equippedWith(cardID(13), aurelia.InstanceID, "Embercleave", "{3}"),
			equippedWith(cardID(14), aurelia.InstanceID, "Loxodon Warhammer", "{3}"),
		}, []protocol.CardView{aurelia}, "Aurelia, the Law Above"},
		{"the commander wearing only Bonesplitter", []protocol.CardView{aurelia,
			swordOfHearthAndHome(cardID(10), germ.InstanceID), germ,
			equippedWith(cardID(11), aurelia.InstanceID, "Bonesplitter", "{1}"),
		}, []protocol.CardView{aurelia, germ}, "Aurelia, the Law Above"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := upToInput(t, pt, sword.InstanceID, tc.board, tc.cands...)
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != noTarget {
				t.Errorf("the heuristic chose %q, want %q", got, noTarget)
			}
			c := heuristic.DefaultConfig()
			c.FlickerChargesEquipment = false
			if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got != tc.off {
				t.Errorf("with FlickerChargesEquipment off it chose %q, want %q (the test no longer shows the difference)", got, tc.off)
			}
		})
	}
}

// A creature of the bot's wearing nothing, out of combat, keeps #7274's
// price: nothing gained, nothing lost, and the pick still wins the tie.
func TestAFlickerOfAnUnequippedCreatureIsUnchanged(t *testing.T) {
	bear := creature(cardID(1), 0, "Bear", 2, 2)
	host := creature(cardID(3), 0, "Host", 2, 2)
	sword := swordOfHearthAndHome(cardID(10), host.InstanceID)
	in := upToInput(t, protocol.LegalTargetsView{Max: 1}, sword.InstanceID, []protocol.CardView{bear, host, sword}, bear)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Bear" {
		t.Errorf("the heuristic chose %q, want the Bear", got)
	}
}
