package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9602 (tap89, seed 89300000 table, round 6): The Great Henge {2}{G}{G}
// cast in the bot's own main phase, with Rampant Growth {1}{G} in hand.
// The reserve for Rampant Growth took two Forests, the least flexible
// sources, so the mana creature that makes every colour was the source
// left to pay the Henge. It was tapped and could not attack, and Rampant
// Growth was not cast that turn, so its Forests stayed untapped. With
// ReserveTakesCreature the reserve takes the creature and a Forest, and
// the Henge pays from four lands.
func henge9602() (protocol.GameView, protocol.CardView, protocol.CardView, []protocol.CardView) {
	f1 := manaLand(cardID(1), 0, "Forest", "Basic Land — Forest", "{G}")
	f2 := manaLand(cardID(2), 0, "Forest", "Basic Land — Forest", "{G}")
	f3 := manaLand(cardID(3), 0, "Forest", "Basic Land — Forest", "{G}")
	taiga := dualLand(cardID(4), 0, "Taiga", "R", "G")
	trail := dualLand(cardID(5), 0, "Game Trail", "R", "G")
	birds := creature(cardID(6), 0, "Birds of Paradise", 4, 5, func(c *protocol.CardView) {
		c.TypeLine = "Creature — Bird"
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W|U|B|R|G}", ColorOptions: [][]string{{"W", "U", "B", "R", "G"}}}}
	})
	henge := spell(cardID(10), 0, "The Great Henge", "{2}{G}{G}")
	henge.TypeLine = "Legendary Artifact"
	growth := spell(cardID(11), 0, "Rampant Growth", "{1}{G}")
	growth.TypeLine = "Sorcery"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(henge, growth)), newSeat(1)},
		withBattlefield(f1, f2, f3, taiga, trail, birds), withTurn(6, 0, "precombat_main"))
	return v, henge, birds, []protocol.CardView{f1, f2, f3, taiga, trail}
}

func TestTheReserveTakesTheManaCreatureAndTheLandsPay9602(t *testing.T) {
	v, henge, birds, lands := henge9602()
	all := append([]protocol.CardView{birds}, lands...)

	price := keepPrice(t, heuristic.New(), v, henge)
	if payers := lockedFor(price, all, 4); payers[birds.InstanceID] {
		t.Errorf("the Henge is paid by %v, Birds of Paradise (4/5) among them (price %.2f)", cardNames(all, payers), price(birds.InstanceID))
	}

	off := heuristic.DefaultConfig()
	off.ReserveTakesCreature = false
	price = keepPrice(t, heuristic.NewWithConfig(off), v, henge)
	if payers := lockedFor(price, all, 4); !payers[birds.InstanceID] {
		t.Errorf("with ReserveTakesCreature off the Henge is paid by %v: the test no longer shows the difference", cardNames(all, payers))
	}
}

// The reserve still keeps the cast payable: with four lands, the Henge
// needs every one, so no land is reserved and the creature is the one
// source kept.
func TestTheCreatureReserveNeverStrandsTheCast9602(t *testing.T) {
	v, henge, birds, lands := henge9602()
	lands = lands[:4]
	v.Battlefield.Cards = append(append([]protocol.CardView(nil), lands...), birds)
	price := keepPrice(t, heuristic.New(), v, henge)
	all := append([]protocol.CardView{birds}, lands...)
	payers := lockedFor(price, all, 4)
	for _, l := range lands {
		if !payers[l.InstanceID] {
			t.Errorf("%s locked with four lands for a four-mana Henge: payers %v", l.Name, cardNames(all, payers))
		}
	}
	if payers[birds.InstanceID] {
		t.Errorf("Birds priced %.2f pays, with four lands for the Henge", price(birds.InstanceID))
	}
}
