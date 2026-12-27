package cardsb

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Binding Negotiation — Sorcery {1}{B}:
//
//	"Target opponent reveals their hand. You may choose a nonland card
//	 from it. If you do, they discard it. Otherwise, you may put a
//	 face-up exiled card they own into their graveyard."
//
// The optional revealed-hand pick (#2115, ADR 0116's 2026-10-05
// amendment): the whole table sees the hand (CR 701.20a), and you may
// choose a nonland card or nothing. A chosen card is discarded.
// Otherwise — you chose nothing, or there was nothing to choose — you
// may choose one face-up card in exile that the player owns, and it is
// put into its owner's graveyard. A face-down exiled card is not
// offered (CR 406.3); its identity is hidden even from you.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "86dc3a41-4fb9-4b1f-8279-2b5edbc7e170",
		Name:         "Binding Negotiation",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		Purpose:      effects.ForTargets(game.TargetPurpose{Slot: 0, Discards: 1}),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ChooseFromRevealedHand{
				Player:   effects.TargetedPlayer(ctx),
				Filter:   effects.Nonland(),
				Label:    "nonland card",
				Optional: true,
				Then:     bindingNegotiationOtherwise,
			}.Apply(ctx)
		},
	})
}

// bindingNegotiationOtherwise is "Otherwise, you may put a face-up
// exiled card they own into their graveyard."
var bindingNegotiationOtherwise = effects.RevealedPickThen("revealed-pick/binding-negotiation-exiled-to-graveyard",
	func(ctx *effects.Context, pick game.RevealedPick) error {
		if len(pick.Chosen) > 0 {
			return nil
		}
		g := ctx.Game
		var offer []uuid.UUID
		if g.Exile != nil {
			for _, c := range g.Exile.Cards {
				if c.Owner == pick.FromPlayer && !c.FaceDown {
					offer = append(offer, c.InstanceID)
				}
			}
		}
		if len(offer) == 0 {
			return nil
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:    ctx.Controller(),
			FromPlayer: pick.FromPlayer,
			Source:     pick.Source,
			Question:   "Binding Negotiation — you may put a face-up exiled card they own into their graveyard",
			Cards:      offer,
			Min:        0,
			Max:        1,
			ThenKey:    bindingNegotiationGraveyard,
			LiveZone:   game.ZoneExile,
		})
		return nil
	})

// bindingNegotiationGraveyard is the chosen exiled card going to its owner's
// graveyard, keyed (#4253): it reads nothing but the cards.
var bindingNegotiationGraveyard = game.RegisterChooseCardsThen("choose-cards/binding-negotiation-exiled-to-graveyard",
	func(g *game.Game, r game.CardsChosen) error {
		return g.PutCardsIntoGraveyardKeyedForEffect(r.Picked, game.KeyedTail{})
	})
