package effects

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Limited Edition Alpha Auras, S82 OLD batch 896 (#5642): the helpers more than one card of the
// batch reads, or that a card needs registered.

// S82OldB896ColorWard is the Ward Auras' "Enchanted creature has protection from <color>. This
// effect doesn't remove this Aura." (Black, Green, Red and White Ward; CR 702.16n): the protection
// instance is minted with the Aura's own id, so the CR 704.5m check passes over it for this Aura
// alone. `letter` is the colour's letter ("R") and `word` its name ("red").
func S82OldB896ColorWard(letter, word string) game.StaticAbility {
	return game.StaticAbility{
		Layer:     game.Layer6Ability,
		Label:     "Enchanted creature has protection from " + word + ". This effect doesn't remove this Aura.",
		AppliesTo: AttachedToSource,
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
			tok := game.ProtectionSparingAura(game.ProtectionFromColor(letter), source.InstanceID)
			c.Abilities = game.AppendKeywordAbility(c.Abilities, tok)
		},
	}
}

// S82OldB896UpkeepDamageToEnchantedCreaturesController is Wanderlust's trigger: "At the beginning
// of the upkeep of enchanted creature's controller, this Aura deals 1 damage to that player." The
// upkeep is that of whoever controls the creature now, and the Aura deals the damage itself.
func S82OldB896UpkeepDamageToEnchantedCreaturesController(name string) game.TriggeredAbility {
	return On(game.EventBeginUpkeep, UpkeepOfEnchantedCreaturesController, name+" — 1 damage to that player",
		func(g *game.Game, item *game.StackItem) error {
			return DealDamage{Source: item.SourceCardID, Target: item.Trigger.Event.Actor, Amount: 1}.Apply(NewContext(g, item))
		})
}

// S82OldB896AspectOfWolf is "Enchanted creature gets +X/+Y, where X is half the number of Forests
// you control, rounded down, and Y is half the number of Forests you control, rounded up": a layer
// 7c modification (CR 613.4c) counted as the layers are applied, over the Forests the Aura's
// controller has.
func S82OldB896AspectOfWolf() game.StaticAbility {
	return game.StaticAbility{
		Label:     "Enchanted creature gets +X/+Y, where X is half the number of Forests you control, rounded down, and Y is half the number of Forests you control, rounded up.",
		Layer:     game.Layer7PT,
		SubLayer:  game.SubLayer7C_Modify,
		AppliesTo: AttachedToSource,
		Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
			forest := source.TextSubtype("Forest")
			n := 0
			for i := range g.Battlefield.Cards {
				f := &g.Battlefield.Cards[i]
				if f.Controller == source.Controller && f.HasSubtype(forest) {
					n++
				}
			}
			c.Power += n / 2
			c.Toughness += n - n/2
		},
	}
}

// S82OldB896EnchantedCanAttackAsThoughHaste is "Enchanted creature can attack as though it had
// haste" (Instill Energy): a layer 6 waiver of summoning sickness for attacking only
// (game.Characteristic.AttackHasteFor with no holder), so every player and planeswalker may be
// attacked while it is summoning sick (CR 302.6). The creature does not gain haste: its {T}
// abilities stay sick.
func S82OldB896EnchantedCanAttackAsThoughHaste() game.StaticAbility {
	return game.StaticAbility{
		Label:     "Enchanted creature can attack as though it had haste.",
		Layer:     game.Layer6Ability,
		AppliesTo: AttachedToSource,
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			if !slices.Contains(c.AttackHasteFor, uuid.Nil) {
				c.AttackHasteFor = append(c.AttackHasteFor, uuid.Nil)
			}
		},
	}
}

// S82OldB896DamageToItsControllerEqualToToughness is Creature Bond's trigger body: "this Aura deals
// damage equal to that creature's toughness to the creature's controller", both read from the
// creature as it last existed on the battlefield (CR 608.2h). A creature with no positive toughness
// gives no damage.
func S82OldB896DamageToItsControllerEqualToToughness(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	info, ok := g.LastKnownPermanentForEffect(item.Trigger.Event.CardID)
	if !ok || info.Toughness <= 0 {
		return nil
	}
	return DealDamage{Source: item.SourceCardID, Target: info.Controller, Amount: info.Toughness}.Apply(NewContext(g, item))
}
