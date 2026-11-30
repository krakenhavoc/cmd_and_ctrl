package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_ignore_effect_costs_helpers.go — S82 seam "ignore-effect-costs"
// (#5458): an Aura's "Enchanted creature can't attack or block, and its
// activated abilities can't be activated" that its creature's controller
// may ignore until end of turn (CR 116.2d), the shape Volrath's Curse and
// Lost in Thought share. Only the price differs.

// IgnorableAuraArrest is the restriction half: Arrest's restriction on the
// enchanted creature, off while that creature's controller is ignoring
// this Aura's effect (game.Game.EffectIgnoredForEffect). A control change
// puts it back: the new controller is not the player ignoring it.
func IgnorableAuraArrest() game.StaticAbility {
	s := RestrictAttachedWhile(func(host *game.Card, g *game.Game, source *game.Card) bool {
		return !g.EffectIgnoredForEffect(host.Controller, source)
	}, game.CantAttackOrBlock|game.CantActivate|game.CantActivateMana)
	s.Label = "Enchanted creature can't attack or block, and its activated abilities can't be activated, unless its controller is ignoring this effect."
	s.Ignorable = true
	return s
}

// IgnorableAuraArrestApplies is the ignore's Applies: the player
// controls the creature this Aura enchants.
func IgnorableAuraArrestApplies(g *game.Game, source *game.Card, player uuid.UUID) bool {
	if source == nil || source.AttachedTo.Kind != game.TargetCard {
		return false
	}
	host, ok := g.LookupCardForEffect(source.AttachedTo.ID)
	return ok && OnBattlefield(g, host.InstanceID) && host.Controller == player && host.IsCreature()
}
