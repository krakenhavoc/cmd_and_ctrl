package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f062_helpers.go — shared shapes for gap7 batch f062 (#6479).

// EquippedPermanentIsACreatureStatic is "Equipped permanent isn't a planeswalker
// and is a creature in addition to its other types" (Luxior, Giada's Gift; Luxior
// and Shadowspear): a layer-4 effect over the permanent it is attached to that
// removes the Planeswalker type and adds Creature (CR 205.1a).
func EquippedPermanentIsACreatureStatic() game.StaticAbility {
	return game.StaticAbility{
		Label:     "Equipped permanent isn't a planeswalker and is a creature in addition to its other types.",
		Layer:     game.Layer4Type,
		AppliesTo: AttachedToSource,
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			kept := make([]string, 0, len(c.Types)+1)
			creature := false
			for _, t := range c.Types {
				switch t {
				case "Planeswalker":
					continue
				case "Creature":
					creature = true
				}
				kept = append(kept, t)
			}
			if !creature {
				kept = append(kept, "Creature")
			}
			c.Types = kept
		},
	}
}

// EquippedGetsPlusOnePerCounterStatic is "Equipped creature gets +1/+1 for each
// counter on it" (Luxior, Giada's Gift; Luxior and Shadowspear): a layer-7c
// modify over the attached permanent, counting every counter it has, loyalty
// included.
func EquippedGetsPlusOnePerCounterStatic() game.StaticAbility {
	return game.StaticAbility{
		Label:     "Equipped creature gets +1/+1 for each counter on it.",
		Layer:     game.Layer7PT,
		SubLayer:  game.SubLayer7C_Modify,
		AppliesTo: AttachedToSource,
		Apply: func(c *game.Characteristic, host *game.Card, _ *game.Game, _ *game.Card) {
			n := 0
			for _, v := range host.Counters {
				n += v
			}
			c.Power += n
			c.Toughness += n
		},
	}
}

// DamageToThatPlayerPerUntappedLand is "<this> deals damage to that player equal
// to the number of untapped lands they control" (Citadel of Pain, Mana Max,
// Afterburner): the player is the one the trigger's event names, the count is read
// as the ability resolves (CR 608.2h), and a player who has left takes nothing.
func DamageToThatPlayerPerUntappedLand(g *game.Game, item *game.StackItem) error {
	player := item.Trigger.Event.Actor
	if p := g.PlayerByIDForEffect(player); p == nil || p.Eliminated {
		return nil
	}
	n := CountControlled(g, player, func(c game.Card) bool { return c.IsLand() && !c.Tapped })
	return DealDamage{Source: item.SourceCardID, Target: player, Amount: n}.Apply(NewContext(g, item))
}
