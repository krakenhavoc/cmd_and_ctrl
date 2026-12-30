package teststo

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// trigger_independence_kruin_trig174_test.go — creature-entry rows from
// #8724 and #8680: closures that asked "The game can't yet compare X's trigger with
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

// #8680 (data124, seeds 12240200 and 12240201): Coercive Recruiter's "gain
// control of target creature until end of turn. Untap it. It gains haste
// and becomes a Pirate" was a closure. A Pirate entering under me beside
// it and Soul Warden: the theft and the gain touch nothing the other
// reads, so no prompt, and the stolen creature is a hasty Pirate.
func TestTrig174CoerciveRecruiterBesideSoulWardenDoesNotAsk(t *testing.T) {
	g, me := board8833(t, nil, "Coercive Recruiter", "Soul Warden")
	life := me.Life
	if asked := cast8833(t, g, me, "Creature — Human Pirate"); asked != nil {
		t.Fatalf("asked: %q", asked.TriggerOrderWhy)
	}
	if me.Life != life+1 {
		t.Errorf("life %d → %d, want Soul Warden's +1", life, me.Life)
	}
	hasty := 0
	for _, c := range g.Battlefield.Cards {
		ch := c.Effective()
		if slices.Contains(ch.Abilities, "haste") && slices.Contains(ch.Subtypes, "Pirate") && c.Controller == me.ID {
			hasty++
		}
	}
	if hasty == 0 {
		t.Error("no creature I control became a hasty Pirate")
	}
}

// Cathars' Crusade puts a counter on each creature I control: which
// creatures those are depends on whether the theft resolved first, so it
// still asks, and not because a row is undescribed.
func TestTrig174CoerciveRecruiterBesideCathartsCrusadeStillAsks(t *testing.T) {
	g, me := board8833(t, map[string]string{"Cathars' Crusade": "Enchantment"}, "Coercive Recruiter", "Cathars' Crusade")
	asked := cast8833(t, g, me, "Creature — Human Pirate")
	if asked == nil {
		t.Fatal("no prompt beside Cathars' Crusade, want one")
	}
	if strings.Contains(asked.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked because a row is undescribed: %q", asked.TriggerOrderWhy)
	}
}
