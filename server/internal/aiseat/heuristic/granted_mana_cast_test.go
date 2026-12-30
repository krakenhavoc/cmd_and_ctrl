package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// granted_mana_cast_test.go is #9899's cast half (granted_mana_cast.go):
// Ring of Unity in hand, priced by what its grant would add.

// ringInHand is seed 2930502, turn 13's shape: Ring of Unity in hand with
// seven lands, a plain artifact and a Signet out, and a ten-drop the bot
// wants the mana for. With grant, the Ring declares its {C}{C} on itself
// and on both artifacts (2 more on the plain one, 1 on the Signet).
func ringInHand(t *testing.T, grant bool) aiseat.Input {
	t.Helper()
	ring := spell(cardID(1), 0, "Ring of Unity", "{7}")
	ring.TypeLine = "Artifact"
	if grant {
		ring.GrantsMana = []protocol.GrantedManaView{{Produced: "{C}{C}", Self: true,
			To: []protocol.GrantedManaRecipientView{{ID: cardID(2), Adds: 2}, {ID: cardID(3), Adds: 1}}}}
	}
	big := spell(cardID(20), 0, "Big Thing", "{10}")
	big.TypeLine = "Creature — Leviathan"
	plain := protocol.CardView{InstanceID: cardID(2), Name: "Plain Rock", TypeLine: "Artifact", ManaCost: "{1}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
	signet := protocol.CardView{InstanceID: cardID(3), Name: "Arcane Signet", TypeLine: "Artifact", ManaCost: "{2}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		ManaAbilities: []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W|U|B|R|G}"}}}
	bf := append(manaLands(7, 0, 100), plain, signet)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(ring, big)), newSeat(1, withHandCount(4))},
		withBattlefield(bf...), withTurn(13, 0, "precombat_main"))
	return input(0, v, passMove(0), castMove(t, 0, cardID(1), "Cast Ring of Unity"))
}

// The Ring's cast is priced above the same cast with no grant declared,
// by the ramp it is; with the switch off the declaration is not read.
func TestRingOfUnityIsPricedByTheManaItsGrantAdds(t *testing.T) {
	with, without := valueOfMove(t, grantedManaPolicy(true), ringInHand(t, true), 1), valueOfMove(t, grantedManaPolicy(true), ringInHand(t, false), 1)
	if with < without+1 {
		t.Errorf("the Ring with its grant declared %.2f, without %.2f: want it priced as the 5 mana it adds", with, without)
	}
	if on, off := valueOfMove(t, grantedManaPolicy(false), ringInHand(t, true), 1), without; on != off {
		t.Errorf("switch off: %.2f with the grant declared, %.2f without; want the same", on, off)
	}
}

// With nothing for it to reach, the Ring is a {C}{C} rock, which is worth
// less than its price as a seven-mana artifact: that price stays.
func TestALoneRingInHandKeepsItsArtifactPrice(t *testing.T) {
	in := ringInHand(t, true)
	in.View.Seats[0].Hand.Cards[0].GrantsMana[0].To = nil
	lone, none := valueOfMove(t, grantedManaPolicy(true), in, 1), valueOfMove(t, grantedManaPolicy(true), ringInHand(t, false), 1)
	if lone != none {
		t.Errorf("a lone Ring %.2f, with no grant declared %.2f: want the same", lone, none)
	}
}
