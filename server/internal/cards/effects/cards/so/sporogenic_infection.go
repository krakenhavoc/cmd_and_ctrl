package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sporogenic Infection — Enchantment — Aura {1}{B} (Duskmourn, #4466):
//
//	"Enchant creature
//	 When this Aura enters, target player sacrifices a creature of their
//	 choice other than enchanted creature.
//	 When enchanted creature is dealt damage, destroy it."
//
// The enters trigger targets a PLAYER (any player, the ruling), who chooses
// the creature, so hexproof on their creatures is irrelevant. The creature
// the Aura enchants is read as the trigger resolves, as it is or as it last
// was if the Aura has left (CR 608.2h), and is not among the choices; a
// player with no other creature sacrifices nothing (CR 701.21a), and a
// target that left leaves nothing to do (CR 608.2b).
//
// The damage trigger is Sleep Magic's condition (any damage dealt to the
// creature this Aura enchants, combat or not) and destroys that creature if it
// is still on the battlefield. Several sources at once are one trigger
// (ThatMuchDamage, ADR 0108).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "659a259d-f75e-4af3-b568-c63225e647de",
		Name:         "Sporogenic Infection",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Sporogenic Infection — target player sacrifices a creature other than enchanted creature",
				sporogenicInfectionEdict),
				effects.TargetPlayer("target player")),
			effects.AboutEventTarget(effects.WithAtBatchEnd(effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Amount > 0 && source.AttachedTo.Kind == game.TargetCard && source.AttachedTo.ID == ev.Target
			}, "Sporogenic Infection — destroy enchanted creature", effects.CrackedSkullDestroy), effects.ThatMuchDamage())),
		},
	})
}

// sporogenicInfectionEdict is the enters trigger's body: the first still
// legal player target sacrifices a creature of their choice other than the
// creature the Aura enchants.
func sporogenicInfectionEdict(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	host := uuid.Nil
	if aura, ok := ctx.SourcePermanent(); ok && aura.AttachedTo.Kind == game.TargetCard {
		host = aura.AttachedTo.ID
	}
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetPlayer {
			g.PlayerSacrificesForEffect(item.SourceCardID, t.ID,
				effects.SacrificeSpec("a creature other than enchanted creature", effects.Creature(), effects.OtherThan(host)),
				"Sporogenic Infection — sacrifice a creature other than enchanted creature")
			return nil
		}
	}
	return nil
}
