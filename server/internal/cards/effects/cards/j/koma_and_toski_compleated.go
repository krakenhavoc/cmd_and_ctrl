package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Koma and Toski, Compleated — Legendary Creature — Phyrexian Serpent Squirrel
// {6}{U}{G}, 7/7 (Unknown Event playtest, gap7 f061, #6479):
//
//	"This spell can't be countered.
//	 At the beginning of each upkeep, create a 1/1 Phyrexian Serpent Squirrel
//	 artifact creature token named Toski's Coil with "Whenever this creature
//	 deals combat damage to a player, draw a card."
//	 Sacrifice another Serpent or Squirrel: Choose one —
//	 • Target creature attacks this turn if able. Its activated abilities
//	   can't be activated this turn.
//	 • Koma and Toski, Compleated gains indestructible until end of turn."
//
// Koma, Cosmos Serpent's shape: the upkeep trigger fires in every player's
// upkeep, "another" Serpent or Squirrel is anything but this creature (the
// token is both), and the first mode is Boiling Blood's attack requirement
// together with Koma's lock on activated abilities, mana abilities included,
// in one until-end-of-turn effect on the one target.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "b57f9ed0-db4e-46dd-9fe6-956958ce6434",
		Name:            "Koma and Toski, Compleated",
		Completeness:    effects.CompletenessFull,
		CantBeCountered: true,
		Triggered: []game.TriggeredAbility{
			effects.AtEachUpkeep("Koma and Toski, Compleated — create Toski's Coil",
				effects.Do(effects.CreateToken{Template: effects.F061TokisCoilToken(), N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice another Serpent or Squirrel: Choose one — Target creature attacks this turn if able. Its activated abilities can't be activated this turn; or Koma and Toski, Compleated gains indestructible until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerRestrict | game.AnswerSurvive},
			Cost:    effects.SacrificeAnotherN(1, "another Serpent or Squirrel", effects.Or(effects.HasSubtype("Serpent"), effects.HasSubtype("Squirrel"))),
			Modes: effects.ChooseOne(
				effects.ModeDoing("Target creature attacks this turn if able. Its activated abilities can't be activated this turn.",
					effects.TargetCreature("target creature"),
					func(_ *game.StackItem, ctx *effects.Context, occ int) error {
						t, ok := effects.ModeTarget(ctx, occ)
						if !ok || t.Kind != game.TargetCard {
							return nil
						}
						return effects.ScopedEffectFor{
							Target: t.ID,
							Mods: []game.Mod{game.AddAttackRequirementMod(uuid.Nil),
								game.AddRestrictionsMod(game.CantActivate | game.CantActivateMana)},
							Duration: effects.DurationUntilEndOfTurn(ctx),
							Label:    "Koma and Toski, Compleated — attacks this turn if able; its activated abilities can't be activated this turn",
						}.Apply(ctx)
					}),
				effects.ModeDoing("Koma and Toski, Compleated gains indestructible until end of turn.", nil,
					func(item *game.StackItem, ctx *effects.Context, _ int) error {
						if !effects.SourceIsStillThisPermanent(ctx.Game, item) {
							return nil
						}
						return effects.GrantKeywordUntilEOT{Target: item.SourceCardID, Keywords: []string{"indestructible"},
							Label: "Koma and Toski, Compleated — indestructible until end of turn"}.Apply(ctx)
					}),
			),
		}},
	})
}
