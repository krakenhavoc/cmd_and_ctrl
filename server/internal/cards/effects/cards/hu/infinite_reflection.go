package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Infinite Reflection — Enchantment — Aura {5}{U} (Commander 2014):
//
//	"Enchant creature
//	 When this Aura enters attached to a creature, each other nontoken
//	 creature you control becomes a copy of that creature.
//	 Nontoken creatures you control enter as a copy of enchanted creature."
//
// The enters trigger names the creature the Aura entered attached to and
// makes every other nontoken creature its controller has a copy of it with no
// duration (CR 707.2, 611.2a). A creature that has left by the time it
// resolves is copied as it last existed (CR 608.2h). The static half is
// #6262's replacement: a nontoken creature entering under the Aura
// controller's control enters as a copy of the enchanted creature, and nothing
// happens while the Aura is attached to no creature.
func init() {
	const label = "Infinite Reflection — each other nontoken creature you control becomes a copy of enchanted creature"
	enters := effects.WhenThisEnters(label, infiniteReflectionEntered)
	// "That creature" is recorded as the ability triggers: by the time it
	// resolves the Aura may have left with its link already broken (CR 704.5m).
	enters.Build = func(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		if source.AttachedTo.Kind == game.TargetCard {
			item.Params.Object, _ = g.PermanentRefForEffect(source.AttachedTo.ID)
		}
		return item
	}
	effects.Register(effects.Spec{
		OracleID:     "5bbcfb73-cccc-47b0-81ae-17eb7c33ff5e",
		Name:         "Infinite Reflection",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Replacements: []game.ReplacementEffect{
			effects.NontokenCreaturesYouControlEnterAsCopyOfEnchanted("Infinite Reflection: nontoken creatures you control enter as a copy of enchanted creature"),
		},
		Triggered: []game.TriggeredAbility{enters},
	})
}

// infiniteReflectionEntered makes each other nontoken creature its controller
// has a copy of the creature the Aura entered attached to.
func infiniteReflectionEntered(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	that := item.Params.Object
	if that.ID == uuid.Nil {
		// A trigger saved before the creature was recorded on it.
		aura, ok := ctx.TriggeringPermanent()
		if !ok || aura.AttachedTo.Kind != game.TargetCard {
			return nil
		}
		that, _ = g.PermanentRefForEffect(aura.AttachedTo.ID)
	}
	others := effects.PermanentsControlledByMatching(g, item.Controller, effects.And(effects.Creature(),
		func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
			return !c.IsToken() && (game.ObjectRef{ID: c.InstanceID, Epoch: c.ObjectEpoch}) != that
		}))
	if len(others) == 0 {
		return nil
	}
	return effects.BecomeCopy{
		Targets:  others,
		OfObject: that,
		Duration: effects.CopyIndefinite,
		Label:    "Infinite Reflection — becomes a copy of the enchanted creature",
	}.Apply(ctx.AsGroupMember())
}
