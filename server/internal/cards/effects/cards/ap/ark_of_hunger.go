package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ark of Hunger — Artifact {2}{R}{W} (Secrets of Strixhaven):
//
//	"Whenever one or more cards leave your graveyard, this artifact deals
//	 1 damage to each opponent and you gain 1 life.
//	 {T}: Mill a card. You may play that card this turn."
//
// The trigger is a batch trigger over cards of the controller's that leave
// a graveyard, by a zone move or by being cast from it
// (whenCardsLeaveYourGraveyard): cards that leave as one event trigger it
// once. Its body is Arbaaz Mir's "damage to each opponent, you gain life".
//
// The mill is a MillToZone whose keyed tail hands the milled card a play
// permission until end of turn (a land is played, a spell cast), out of
// exile if a replacement put it there instead (Rest in Peace, CR 701.17c).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2c654772-c786-4966-a46e-9556bbf31d7c",
		Name:         "Ark of Hunger",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.GraveyardMovesOnly(effects.TriggerWithPurpose(effects.OncePerBatch(effects.OnAny(effects.LeftGraveyardEvents, effects.WhenCardsLeaveYourGraveyard,
				"Ark of Hunger — 1 damage to each opponent and you gain 1 life",
				effects.B34DamageEachOpponentAndGainLife(1, 1))),
				game.Purpose{GraveyardLeavePayoff: &game.GraveyardLeavePayoff{OncePerBatch: true, DamageEachOpponent: 1}})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Mill a card. You may play that card this turn.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.TapCost(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.MillToZone{
					Player:   item.Controller,
					N:        1,
					ThenTail: ctx.ItemTail(arkOfHungerMilled),
				}.Apply(ctx)
			},
		}},
	})
}

// arkOfHungerMilled is "you may play that card this turn" over the card
// milled. An on-disk key.
var arkOfHungerMilled = effects.CardTail("ark-of-hunger/play-the-milled-card", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if !effects.StillFindableMilled(ctx.Game, id) {
			continue
		}
		ctx.Game.GrantCastPermissionOverCardForEffect(id, game.CastPermission{
			Player:     ctx.Controller(),
			Duration:   ctx.Game.UntilEndOfTurnDuration(),
			Source:     ctx.Source(),
			SourceName: "Ark of Hunger",
			Label:      "Ark of Hunger — play the milled card this turn",
		})
	}
	return nil
})
