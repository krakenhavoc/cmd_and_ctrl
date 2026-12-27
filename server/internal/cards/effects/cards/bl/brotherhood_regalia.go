package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Brotherhood Regalia — Artifact — Equipment {2}:
//
//	"Equipped creature has ward {2}, is an Assassin in addition to its
//	 other types, and can't be blocked.
//	 Equip legendary creature {1}
//	 Equip {3}"
//
// Three granted clauses, three different mechanisms, none of them
// new:
//
//   - Ward is a TRIGGERED ability (CR 702.21a), not a keyword, so it
//     is granted the way Lavaspur Boots grants haste-plus-ward:
//     WardAttached puts the trigger on the EQUIPMENT, watching for its
//     current host becoming a target.
//   - "Is an Assassin in addition to its other types" is a Layer 4
//     type ADD (not a replace — SetAttachedTypes is for "is a Forest",
//     this card never says "is"). No existing helper adds exactly one
//     subtype to an attached permanent, so it is one inline
//     StaticAbility literal, the same shape Coercive Recruiter's
//     "becomes a Pirate in addition to its other types" uses.
//   - "Can't be blocked" is the CR 509.1b restriction
//     RestrictAttached(game.CantBeBlocked) already carries for Aether
//     Tunnel.
//
// TWO EQUIP ABILITIES, the Blackblade Reforged shape: the cheap one
// narrowed to Legendary() creatures, the plain one open to any.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d169738e-af0b-4488-a399-3aa1d1933aa1",
		Name:         "Brotherhood Regalia",
		Completeness: effects.CompletenessFull,
		Static: effects.OnePrintedEffect("Equipped creature has ward {2}, is an Assassin in addition to its other types, and can't be blocked.",
			game.StaticAbility{
				Label:     "Equipped creature is an Assassin in addition to its other types.",
				Layer:     game.Layer4Type,
				AppliesTo: effects.AttachedToSource,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					// "Assassin" is a word of the Equipment's text (CR 612.2, #3984).
					assassin := source.TextSubtype("Assassin")
					if !effects.EotHasType(c.Subtypes, assassin) {
						c.Subtypes = append(c.Subtypes, assassin)
					}
				},
			},
			effects.RestrictAttached(game.CantBeBlocked),
		),
		Triggered: []game.TriggeredAbility{
			effects.WardAttached(effects.WardMana("{2}"), "Brotherhood Regalia — ward {2}"),
		},
		Activated: []effects.ActivatedAbility{
			effects.EquipOnlyAbility("Equip legendary creature {1}", "{1}",
				effects.TargetCreature("target legendary creature you control", effects.YouControl(), effects.Legendary())),
			effects.EquipAbility("{3}"),
		},
	})
}
