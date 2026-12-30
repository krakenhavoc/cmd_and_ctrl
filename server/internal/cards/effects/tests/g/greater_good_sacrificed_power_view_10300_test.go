package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestGreaterGoodOnTheStackCarriesTheSacrificedPower is #10300: while a
// Greater Good activation waits on the stack, its StackItemView carries the
// power the sacrificed creature last had (CR 608.2h), here a printed 2/2
// with a +1/+1 counter, so the bot can count the cards it will draw.
func TestGreaterGoodOnTheStackCarriesTheSacrificedPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	greaterGood := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Greater Good", TypeLine: "Enchantment",
		OracleID: effectstest.GreaterGoodOracle, Owner: me.ID, Controller: me.ID,
	})
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
		Counters: map[string]int{game.CounterPlusOne: 1},
	})
	if err := g.ActivateCatalogAbility(me.ID, greaterGood, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{bear}}); err != nil {
		t.Fatalf("activate Greater Good: %v", err)
	}
	if !me.Graveyard.Contains(bear) {
		t.Fatal("setup: the bear was sacrificed to pay the cost")
	}
	v := protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String())
	var found bool
	for _, it := range v.StackItems {
		if it.Kind != "activated" || it.SourceCardID != greaterGood.String() {
			continue
		}
		found = true
		if it.SacrificedPower != 3 {
			t.Errorf("Greater Good's item carries sacrificed_power %d; want 3 (a 2/2 with a +1/+1 counter)", it.SacrificedPower)
		}
	}
	if !found {
		t.Fatalf("Greater Good's activation is not on the stack: %+v", v.StackItems)
	}
}
