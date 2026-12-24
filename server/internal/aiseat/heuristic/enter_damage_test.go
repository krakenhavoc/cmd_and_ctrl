package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enter_damage_test.go pins Config.PriceEnterDamage (#8051,
// enter_damage.go): a permanent whose enters trigger deals 3 damage to a
// creature an opponent controls is priced by the best opposing creature
// that damage kills.

const castSky = "Cast Skysovereign, Consul Flagship"

// skyWindow is a four-seat main phase with Skysovereign in hand and five
// lands, and one creature on the battlefield of the given seat, power
// and toughness.
func skyWindow(t *testing.T, seat, power, toughness int) aiseat.Input {
	t.Helper()
	id := cardID(20)
	sky := protocol.CardView{InstanceID: id, Name: "Skysovereign, Consul Flagship", TypeLine: "Legendary Artifact — Vehicle", ManaCost: "{5}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		Purpose: &protocol.PurposeView{EntersDamagesCreature: 3}}
	bf := manaLands(5, 0, 100)
	bf = append(bf, creature(cardID(30), seat, "Some Creature", power, toughness))
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(sky)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...),
		withTurn(5, 0, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, id, castSky))
}

func noEnterDamage() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceEnterDamage = false
	return heuristic.NewWithConfig(cfg)
}

// Data79's window: 3 damage kills an opposing 8/3.
func TestEnterDamagePricesTheKill(t *testing.T) {
	in := skyWindow(t, 1, 8, 3)
	if on, off := rankValue(t, heuristic.New(), in, castSky), rankValue(t, noEnterDamage(), in, castSky); on <= off+1 {
		t.Errorf("Skysovereign with an opposing 8/3 is %.2f, %.2f with the switch off: want the kill added", on, off)
	}
}

// Damage that kills nothing is not priced.
func TestEnterDamageNeedsAKill(t *testing.T) {
	in := skyWindow(t, 1, 4, 4)
	if on, off := rankValue(t, heuristic.New(), in, castSky), rankValue(t, noEnterDamage(), in, castSky); !nearly(on, off) {
		t.Errorf("Skysovereign with only an opposing 4/4 is %.2f, want %.2f as before", on, off)
	}
}

// The bot's own creatures are no pick.
func TestEnterDamageSparesItsOwn(t *testing.T) {
	in := skyWindow(t, 0, 8, 3)
	if on, off := rankValue(t, heuristic.New(), in, castSky), rankValue(t, noEnterDamage(), in, castSky); !nearly(on, off) {
		t.Errorf("Skysovereign with only its own 8/3 is %.2f, want %.2f as before", on, off)
	}
}
