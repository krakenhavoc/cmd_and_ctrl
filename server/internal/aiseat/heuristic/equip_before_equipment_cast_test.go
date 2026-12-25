package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// equip_before_equipment_cast_test.go is #8189. Seed 11400105, seat 1,
// turn 8: Sword of Fire and Ice sat unattached beside Lyra Dawnbringer,
// and the bot cast Loxodon Warhammer with the mana that would have
// equipped it.

const warhammerCast = "Cast Loxodon Warhammer"

// swordBeside is the bot's board: Lyra, the Sword unattached, three
// lands, three opponents, and the card in hand the decision casts.
func swordBeside(t *testing.T, inHand protocol.CardView) aiseat.Input {
	sword := grantingEquipment(cardID(4), "Sword of Fire and Ice", "{2}",
		"Attached creature gets +2/+2.", "Attached creature has protection from red and protection from blue.")
	v := newView([]protocol.PlayerView{newSeat(0, withHand(inHand)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(
			creature(cardID(1), 0, "Lyra Dawnbringer", 5, 5, keywords("flying", "first strike", "lifelink")),
			sword,
			creature(cardID(20), 1, "Grizzly Bears", 2, 2),
			land(cardID(10), 0), land(cardID(11), 0), land(cardID(12), 0),
		),
		withTurn(8, 0, "precombat_main"))
	cast := castMove(t, 0, inHand.InstanceID, "Cast "+inHand.Name)
	cast.Cost = &legal.MoveCost{Mana: inHand.ManaCost}
	equip := equipOnto(t, cardID(4), cardID(1), "Lyra")
	equip.Cost = &legal.MoveCost{Mana: "{2}"}
	return input(0, v, passMove(0), cast, equip)
}

func warhammer() protocol.CardView {
	c := handSpell(cardID(30), "Loxodon Warhammer", "Artifact — Equipment", "{3}")
	c.AbilityRows = []protocol.AbilityRowView{
		{Kind: "static", Label: "Attached creature gets +3/+0."},
		{Kind: "static", Label: "Attached creature has trample and lifelink."},
	}
	return c
}

func offEquipBeforeCast() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.EquipBeforeEquipmentCast = false
	return heuristic.NewWithConfig(c)
}

func TestTheEquipmentInPlayIsEquippedBeforeAnotherIsCast(t *testing.T) {
	in := swordBeside(t, warhammer())
	if got := chose(t, in, decide(t, offEquipBeforeCast(), in)); got != warhammerCast {
		t.Fatalf("with the switch off the bot chose %q, want the Warhammer the log had", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Equip onto Lyra" {
		t.Errorf("the bot chose %q: the Sword in play goes on Lyra before a second Equipment is cast (#8189)", got)
	}
}

// The guards: an Equipment that attaches itself as it enters (Embercleave,
// a living weapon) and an Equipment creature are cast as before.
func TestASelfAttachingOrCreatureEquipmentIsStillCast(t *testing.T) {
	cleave := warhammer()
	cleave.Name = "Embercleave"
	cleave.AbilityRows = append([]protocol.AbilityRowView{{Kind: "triggered", Label: "Attach it to target creature you control", Enters: true}}, cleave.AbilityRows...)
	sash := warhammer()
	sash.Name, sash.TypeLine = "Lion Sash", "Artifact Creature — Equipment Cat"
	sash.Power, sash.Toughness = 1, 1
	for _, c := range []protocol.CardView{cleave, sash} {
		in := swordBeside(t, c)
		want := chose(t, in, decide(t, offEquipBeforeCast(), in))
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != want {
			t.Errorf("%s: the bot chose %q, want %q as with the switch off", c.Name, got, want)
		}
	}
}

// A Sword's combat-damage trigger waits for the equipped creature
// (host_trigger), so a Sword in hand is still an Equipment that attaches
// to nothing as it is cast.
func TestAHostTriggerIsNotTheCardsOwnTrigger(t *testing.T) {
	sword := warhammer()
	sword.Name = "Sword of Body and Mind"
	sword.AbilityRows = append(sword.AbilityRows, protocol.AbilityRowView{Kind: "triggered", Label: "Create a Wolf, mill ten", HostTrigger: "combat_damage"})
	in := swordBeside(t, sword)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Equip onto Lyra" {
		t.Errorf("the bot chose %q: a Sword in hand attaches to nothing as it is cast (#8189)", got)
	}
}
