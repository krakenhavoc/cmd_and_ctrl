package heuristic_test

import (
	"context"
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

// #7635 still runs after this: when the Equipment in play only adds power
// and toughness and the mana does not pay for its equip and a creature in
// hand, the creature is cast. With mana for both, the equip goes first.
func TestACreatureStillGoesBeforeThePlainEquipInItsPlace(t *testing.T) {
	for _, tc := range []struct {
		name string
		rows []string
		mana int
		want string
	}{
		{"a plain pump, mana for one", []string{"Attached creature gets +2/+0."}, 3, "Cast Goblin Recruit"},
		{"a plain pump, mana for both", []string{"Attached creature gets +2/+0."}, 4, "Equip onto Lyra"},
		{"a keyword too, mana for one", []string{"Attached creature gets +2/+0 and has trample."}, 3, "Equip onto Lyra"},
	} {
		in := swordBeside(t, warhammer())
		v := &in.View
		for i := range v.Battlefield.Cards {
			if c := &v.Battlefield.Cards[i]; c.InstanceID == cardID(4) {
				*c = grantingEquipment(cardID(4), "Bonesplitter", "{2}", tc.rows...)
			}
		}
		for i := 3; i < tc.mana; i++ {
			v.Battlefield.Cards = append(v.Battlefield.Cards, land(cardID(10+i), 0))
		}
		recruit := handSpell(cardID(31), "Goblin Recruit", "Creature — Goblin", "{R}{R}")
		recruit.Power, recruit.Toughness = 2, 1
		v.Seats[0].Hand.Cards = append(v.Seats[0].Hand.Cards, recruit)
		cast := castMove(t, 0, cardID(31), "Cast Goblin Recruit")
		cast.Cost = &legal.MoveCost{Mana: "{R}{R}"}
		in.Moves = append(in.Moves, cast)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
			t.Errorf("%s: the bot chose %q, want %q (#7635)", tc.name, got, tc.want)
		}
	}
}

// A free equip takes the cast's place once, not again while its host is
// still there (#2777), and again once the host has left (#8188). So a free
// equip that did not resolve can't put the cast off for the whole turn.
func TestAFreeEquipGoesBeforeTheCastOnceAHost(t *testing.T) {
	withHammer := func(adelineAlive bool, step string) aiseat.Input {
		in := greavesAfterCombat(t, adelineAlive, step)
		withHand(warhammer())(&in.View.Seats[0])
		in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, land(cardID(11), 0), land(cardID(12), 0))
		cast := castMove(t, 0, cardID(30), warhammerCast)
		cast.Cost = &legal.MoveCost{Mana: "{3}"}
		in.Moves = append(in.Moves, cast)
		return in
	}
	for _, tc := range []struct {
		name         string
		adelineAlive bool
		want         string
	}{
		{"the host is still there", true, warhammerCast},
		{"the host has left", false, "Equip onto Lyra"},
	} {
		p := heuristic.New()
		firstGreavesOntoAdeline(t, p)
		in := withHammer(tc.adelineAlive, "postcombat_main")
		if got := chose(t, in, decide(t, p, in)); got != tc.want {
			t.Errorf("%s: the bot chose %q, want %q", tc.name, got, tc.want)
		}
	}
}

// The equip is not the turn plan's first cast, so it carries none of that
// cast's payment prices (#8821), which the runner reads on a cast only.
func TestTheEquipCarriesNoPlanPayment(t *testing.T) {
	in := swordBeside(t, warhammer())
	recruit := handSpell(cardID(31), "Goblin Recruit", "Creature — Goblin", "{R}{R}")
	recruit.Power, recruit.Toughness = 2, 1
	in.View.Seats[0].Hand.Cards = append(in.View.Seats[0].Hand.Cards, recruit)
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, land(cardID(13), 0), land(cardID(14), 0))
	cast := castMove(t, 0, cardID(31), "Cast Goblin Recruit")
	cast.Cost = &legal.MoveCost{Mana: "{R}{R}"}
	in.Moves = append(in.Moves, cast)
	if _, tr, err := offEquipBeforeCast().DecideTraced(context.Background(), in); err != nil || len(tr.Plan) != 2 {
		t.Fatalf("with the switch off the plan is %v (%v), want the Warhammer and the Recruit", tr.Plan, err)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Equip onto Lyra" || d.KeepPrices != nil {
		t.Errorf("the bot chose %q with payment prices %v, want the equip and none", got, d.KeepPrices)
	}
}
