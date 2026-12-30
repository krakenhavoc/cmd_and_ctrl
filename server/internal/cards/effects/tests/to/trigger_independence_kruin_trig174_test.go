package teststo

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// trigger_independence_kruin_trig174_test.go — #8724's creature-entry
// rows: closures that asked "The game can't yet compare X's trigger with
// the others" beside every partner.

// #8724: Kruin Striker's "+1/+0 and trample until end of turn" was a
// closure. A Bear entering beside it and Soul Warden: the pump and the
// gain touch nothing the other reads, so no prompt, and the Striker gets
// +1/+0 and trample.
func TestTrig174KruinStrikerBesideSoulWardenDoesNotAsk(t *testing.T) {
	g, me := board8833(t, nil, "Kruin Striker", "Soul Warden")
	life := me.Life
	before := map[uuid.UUID]int{}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Kruin Striker" {
			before[c.InstanceID] = effectstest.EffectivePower(t, g, c.InstanceID)
		}
	}
	if asked := cast8833(t, g, me, "Creature — Bear"); asked != nil {
		t.Fatalf("asked: %q", asked.TriggerOrderWhy)
	}
	if me.Life != life+1 {
		t.Errorf("life %d → %d, want Soul Warden's +1", life, me.Life)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name != "Kruin Striker" {
			continue
		}
		if p := effectstest.EffectivePower(t, g, c.InstanceID); p != before[c.InstanceID]+1 {
			t.Errorf("the Striker's power is %d, want %d", p, before[c.InstanceID]+1)
		}
		if !slices.Contains(c.Effective().Abilities, "trample") {
			t.Errorf("the Striker has no trample: %v", c.Effective().Abilities)
		}
	}
}
