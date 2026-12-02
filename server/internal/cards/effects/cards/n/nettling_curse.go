package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nettling Curse — Enchantment — Aura {2}{B} (Dissension, S82 OLD gap d072,
// #5598):
//
//	"Enchant creature
//	 Whenever enchanted creature attacks or blocks, its controller loses 3 life.
//	 {1}{R}: Enchanted creature attacks this turn if able."
//
// Sinister Possession's trigger (one per attack and per block, the loss by the
// enchanted creature's controller) at 3, and Basandra's requirement mod on the
// creature the Aura enchants as the ability resolves (CR 508.1d: it binds only
// its controller, and only if the creature can attack).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "93d575b3-0fff-4fc6-85c6-3a8a9d672d6f",
		Name:         "Nettling Curse",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{
			effects.S82OldB405EnchantedAttacksOrBlocksLoseLife("Nettling Curse — the enchanted creature's controller loses 3 life", 3),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{R}: Enchanted creature attacks this turn if able.",
			Purpose: game.Purpose{Answers: game.AnswerRestrict},
			Cost:    effects.ManaCost("{1}{R}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				aura, ok := g.LookupCardForEffect(item.SourceCardID)
				if !ok || !effects.OnBattlefield(g, item.SourceCardID) {
					return nil
				}
				host := g.AttachedHostOf(&aura)
				if host == nil {
					return nil
				}
				ctx := effects.NewContext(g, item)
				return effects.ScopedEffectFor{
					Target:   host.InstanceID,
					Mods:     []game.Mod{game.AddAttackRequirementMod(uuid.Nil)},
					Duration: effects.DurationUntilEndOfTurn(ctx),
					Label:    "Nettling Curse — attacks this turn if able",
				}.Apply(ctx)
			},
		}},
	})
}
