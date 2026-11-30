package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vesuvan Doppelganger — Creature — Shapeshifter {3}{U}{U}, 0/0 (Limited Edition
// Alpha, S82 OLD batch 904, #5642):
//
//	"You may have this creature enter as a copy of any creature on the
//	 battlefield, except it doesn't copy that creature's color and it has "At the
//	 beginning of your upkeep, you may have this creature become a copy of target
//	 creature, except it doesn't copy that creature's color and it has this
//	 ability.""
//
// Clone's entry replacement and Cryptoplasm's upkeep copy, with the one
// exception both use: the copiable values keep the Doppelganger's own colour,
// blue (CR 707.9b), and drop any colour-defining ability the copied card has
// (CR 707.9d). The upkeep ability is a granted bundle so the copy has it
// whatever it copied; unlike Cryptoplasm's it targets "target creature", not
// "another", so it may name itself (a copy of itself changes nothing). A
// target that has gone, or a Doppelganger that left and came back as a new
// object (CR 400.7), copies nothing.
//
// No simplification.
func init() {
	const grant = "vesuvan-doppelganger/upkeep-copy"
	const text = "At the beginning of your upkeep, you may have this creature become a copy of target creature, except it doesn't copy that creature's color and it has this ability."
	const label = "Vesuvan Doppelganger — you may have this creature become a copy of target creature, except it doesn't copy that creature's color and it has this ability"
	except := func(v *game.PrintedValues) {
		v.Colors = []string{"U"}
		v.ColorCDADropped = true
		v.GrantAbility(grant)
	}
	build := func() game.TriggeredAbility {
		return effects.Targeting(
			effects.Optional(effects.AtYourUpkeep(label, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				return effects.BecomeCopy{
					Targets:  []uuid.UUID{item.SourceCardID},
					Of:       id,
					Duration: effects.CopyIndefinite,
					Except:   except,
					Label:    "Vesuvan Doppelganger — becomes a copy",
				}.Apply(ctx)
			}), "Vesuvan Doppelganger — have it become a copy of target creature?"),
			effects.TargetCreature("target creature"))
	}
	effects.Register(effects.Spec{
		OracleID:     "aeaccab9-3e2c-4a40-a483-52c4972b2014",
		Name:         "Vesuvan Doppelganger",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.EntersAsCopyOf(
				"Vesuvan Doppelganger",
				effects.AnyCreatureOnBattlefield,
				func(_ *game.ReplacementEvent, v *game.PrintedValues, _ *game.Game, _ *game.Card) { except(v) },
			),
		},
		Triggered: []game.TriggeredAbility{build()},
		Grants: []effects.AbilityGrant{{
			Key:       grant,
			Triggered: []game.TriggeredAbility{build()},
			Text:      text,
		}},
	})
}
