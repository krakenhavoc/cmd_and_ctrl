package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Knight of Land Drops — Legendary Creature — Human Knight {1}{R}, 1/1 (Unknown Event playtest, S8-14 #6479):
//
//	"Partner with Knight (You may select any legendary Knight to be this creature's partner. It doesn't have to
//	 have Partner. You don't search for a Knight when this enters the battlefield.)
//	 Knights you control have haste and "At the beginning of your end step, if you didn't play a land this turn,
//	 you may discard a card, then draw a card.""
//
// "Partner with Knight" is a deck-construction pair rule, read off the oracle
// text by the lobby's deck checker (internal/deck, commander_variants.go): the
// second commander is any legendary Knight. As its reminder says, nothing is
// searched for, so the card has no entry trigger. The second line is a tribal
// keyword grant and a granted triggered ability (ADR 0093) on your Knights,
// itself included. The granted trigger's "if you didn't play a land this
// turn" is an intervening "if" (CR 603.4), and "you may" covers the whole
// "discard a card, then draw a card" (CR 603.5): a yes with an empty hand
// still draws.
//
// No simplification.
const knightOfLandDropsGrant = "the-knight-of-land-drops/end-step-rummage"

func init() {
	const label = "The Knight of Land Drops — you may discard a card, then draw a card"
	effects.Register(effects.Spec{
		OracleID:     "fb3d0a19-b759-4d48-b60c-54eab21413d7",
		Name:         "The Knight of Land Drops",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: knightOfLandDropsGrant,
			Triggered: []game.TriggeredAbility{
				effects.Optional(effects.InterveningIfYou("you didn't play a land this turn", knightOfLandDropsNoLand,
					effects.AtYourEndStep(label, func(g *game.Game, item *game.StackItem) error {
						return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
							Player:   item.Controller,
							Source:   item.SourceCardID,
							N:        1,
							Question: "The Knight of Land Drops — discard a card, then draw a card",
						}, effects.CharmingScoundrelDraw, nil)
					})), "Discard a card, then draw a card?"),
			},
			Text: "At the beginning of your end step, if you didn't play a land this turn, you may discard a card, then draw a card.",
		}},
		Static: []game.StaticAbility{
			effects.TribalKeywordGrant(effects.TribeFilter{Tribes: []string{"Knight"}, YoursOnly: true}, "haste"),
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Knight"}, YoursOnly: true}, knightOfLandDropsGrant),
		},
	})
}

// knightOfLandDropsNoLand is "you didn't play a land this turn".
func knightOfLandDropsNoLand(g *game.Game, you uuid.UUID) bool {
	return g.LandsPlayedThisTurnFor(you) == 0
}
