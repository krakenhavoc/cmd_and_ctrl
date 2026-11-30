package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Soul Foundry — Artifact {4} (Commander 2019, #5517):
//
//	"Imprint — When this artifact enters, you may exile a creature card from
//	 your hand.
//	 {X}, {T}: Create a token that's a copy of the exiled card. X is the mana
//	 value of that card."
//
// Prototype Portal's shape with a creature card: the imprint exiles the card
// LINKED to this Foundry object (CR 607.2a). The activation's {X} is defined
// by the text (CR 107.3c, #6240): the engine prices it as generic mana equal
// to the mana value of the card exiled with this Foundry
// (XIsTheManaValueOfTheExiledCard), nothing asks for an X, and with nothing
// imprinted it costs only {T} and makes nothing. The token copies the card as
// it sits in exile, by its printed copiable values (CR 707.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "47068c31-d07d-473c-aa89-6de8625f74df",
		Name:         "Soul Foundry",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Soul Foundry — you may exile a creature card from your hand",
				effects.ImprintCreatureCardFromHand("Soul Foundry — you may exile a creature card from your hand")),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}, {T}: Create a token that's a copy of the exiled card. X is the mana value of that card.",
			Cost:    effects.Plus(effects.XIsTheManaValueOfTheExiledCard(), effects.TapCost()),
			Purpose: game.Purpose{Tokens: 1, Answers: game.AnswerMakesBlocker},
			Effect:  effects.TokenCopyOfTheExiledCard,
		}},
	})
}
