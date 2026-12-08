package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Inspiring Easel — Artifact {U}{R} (Alchemy: Secrets of Strixhaven, S82
// GAP8 g008, #6479):
//
//	"{T}: Add one mana of any color. Spend this mana only to cast an instant
//	 or sorcery spell.
//	 {T}: Choose an instant or sorcery card in your hand. It perpetually
//	 incorporates {U}{R} and gains 'When you cast this spell, copy it. You
//	 may choose new targets for the copy.' Activate only as a sorcery."
//
// Incorporate is S8-01's. The gained trigger is a bundle this card registers
// (ADR 0093), granted perpetually and harvested from the stack when the card
// is cast: it copies the spell for its caster, who may choose new targets, and
// copies from last-known information if the spell has left the stack.
//
// No simplification.
func init() {
	const key = "inspiring-easel/cast-copy"
	effects.Register(effects.Spec{
		OracleID:     "7121d90d-e15d-4576-a1f9-58e0e3c01957",
		Name:         "Inspiring Easel",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:         effects.ManaAbilityCost{Tap: true},
			Produced:     "{W|U|B|R|G}",
			Restrictions: []string{effects.ManaRestrictCast, game.ManaRestrictAnyType("Instant", "Sorcery")},
			Label:        "Add one mana of any color. Spend this mana only to cast an instant or sorcery spell",
		}},
		Grants: []effects.AbilityGrant{{
			Key: key,
			Triggered: []game.TriggeredAbility{
				effects.WhenYouCastThisSpell("This spell — copy it; you may choose new targets for the copy", func(g *game.Game, item *game.StackItem) error {
					return effects.CopySpell{
						StackID:          item.SourceCardID,
						Controller:       item.Controller,
						Count:            1,
						ChooseNewTargets: true,
						FromLastKnown:    true,
					}.Apply(effects.NewContext(g, item))
				}),
			},
			Text: "When you cast this spell, copy it. You may choose new targets for the copy.",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:        "{T}: Choose an instant or sorcery card in your hand. It perpetually incorporates {U}{R} and gains \"When you cast this spell, copy it. You may choose new targets for the copy.\" Activate only as a sorcery.",
			Cost:         effects.TapCost(),
			SorcerySpeed: true,
			Effect: effects.Gap7ChooseInHand("choose-cards/inspiring-easel-grant", "Inspiring Easel — choose an instant or sorcery card in your hand",
				func(c game.Card) bool { return c.IsInstant() || c.IsSorcery() },
				effects.Gap8IncorporateAndGrant("Inspiring Easel", "{U}{R}", key)),
		}},
	})
}
