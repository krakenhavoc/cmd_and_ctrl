package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mijo, the Bull — Legendary Creature — Ox Athlete {2}{R}, 2/3 (Unknown Event
// playtest, gap7 f063, #6479):
//
//	"When Mijo enters, create a colorless Equipment artifact token named Rock with
//	 "Equipped creature has "{1}, {T}, Sacrifice Rock: This creature deals 2
//	 damage to any target." and equip {1}.
//	 From Downtown — If a source you control would deal exactly 2 damage to a
//	 permanent or player, it deals 3 damage instead."
//
// The Rock is Toggo, Goblin Weaponsmith's token. From Downtown is Angrath's
// Marauders' read of the damage event's source (as it last existed, CR 608.2h) and
// Torbran's replacement with a fixed amount: exactly two, from a source its
// controller controls, to any permanent or player, combat or not, becomes three.
// The Rock's own 2 damage is one such damage, so it deals 3 while Mijo is out.
// Damage of any other amount is untouched, and a source you do not control is
// not affected.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b7af87c7-1f69-4224-a84a-2d3a8f5f1cd6",
		Name:         "Mijo, the Bull",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Mijo, the Bull — create a Rock Equipment token", effects.Do(effects.CreateToken{Template: effects.RockEquipmentToken(), N: 1})),
		},
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if src == nil || ev.Kind != game.RepEventDamage || ev.DamageAmount != 2 || ev.DamageSource == uuid.Nil {
					return false
				}
				return effects.DamageSourceControlledBy(ev, g, src.Controller)
			},
			Commutes: game.CommuteDamageAdd,
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.DamageAmount++
				return nil
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Mijo, the Bull — From Downtown: exactly 2 damage becomes 3",
		}},
	})
}
