package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Niambi, Beloved Protector — Legendary Creature — Human Cleric {W}{U}, 2/2
// (Alchemy: Dominaria United, S82 GAP7 f120, #6479):
//
//	"Flash
//	 When Niambi, Beloved Protector enters, if you cast it, choose target
//	 nonlegendary creature card in your graveyard that was put there from the
//	 battlefield this turn. Return it to the battlefield. It perpetually gains
//	 "Whenever this creature becomes the target of a spell or ability, draw a
//	 card. This ability triggers only once each turn.""
//
// The enters trigger has the intervening "if you cast it" (CR 603.4). The
// creature returns as a new object (CR 400.7) and its card keeps the granted
// trigger from then on (S7-04, a bundle this card registers, ADR 0093); the
// per-turn limit is the engine's trigger tally of that object.
//
// No simplification.
const niambiGrant = "niambi-beloved-protector/draw-on-target"

func init() {
	const grantLabel = "Niambi, Beloved Protector — draw a card (this creature became the target of a spell or ability)"
	effects.Register(effects.Spec{
		OracleID:        "9b92bca3-5600-4c75-a756-86a46e14530a",
		Name:            "Niambi, Beloved Protector",
		Purpose:         game.Purpose{Answers: game.AnswerSurvive | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Grants: []effects.AbilityGrant{{
			Key: niambiGrant,
			Triggered: []game.TriggeredAbility{
				effects.On(game.EventBecomesTarget, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
					return effects.Self(ev, source, lki, g) && !effects.B11TriggeredThisTurn(g, source.InstanceID, grantLabel)
				}, grantLabel, effects.Do(effects.DrawCards{N: 1})),
			},
			Text: "Whenever this creature becomes the target of a spell or ability, draw a card. This ability triggers only once each turn.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.On(game.EventETB, effects.AllOf(effects.Self, effects.GeologicalAppraiserWasCast),
					"Niambi, Beloved Protector — return target nonlegendary creature card put into your graveyard from the battlefield this turn; it perpetually gains a draw trigger",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						t, ok := ctx.ClauseTarget(0)
						if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
							return nil
						}
						if err := (effects.ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneBattlefield}).Apply(ctx); err != nil {
							return err
						}
						return effects.PerpetuallyModifyCard(ctx, t.ID, game.GrantAbilitiesMod(niambiGrant))
					}),
				effects.TargetCardInGraveyard("target nonlegendary creature card in your graveyard that was put there from the battlefield this turn",
					effects.Creature(), effects.Not(effects.Legendary()), effects.YouOwn(), effects.PutThereFromTheBattlefieldThisTurn)),
		},
	})
}
