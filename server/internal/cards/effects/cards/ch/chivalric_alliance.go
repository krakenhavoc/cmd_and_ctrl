package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Chivalric Alliance — Enchantment {1}{W} (EDHREC rank 3034):
//
//	"Whenever you attack with two or more creatures, draw a card.
//	 {2}, Discard a card: Create a 2/2 white and blue Knight creature
//	 token with vigilance."
//
// The Wilds of Eldraine go-wide draw engine. The trigger fires once
// per attack declaration with two or more creatures
// (WheneverYouAttackWithAtLeast), so an additional combat draws again.
//
// The Knight-making ability is a CR 602 activation with a discard
// cost (#1381): Plus(ManaCost("{2}"), DiscardACard()), the same
// component Cryptbreaker's tap ability pays.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9b8d9236-0452-4509-aca4-a53a399fff85",
		Name:         "Chivalric Alliance",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouAttackWithAtLeast(2, b28ChivalricAllianceLabel, effects.Do(effects.DrawCards{N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, Discard a card: Create a 2/2 white and blue Knight creature token with vigilance.",
			Purpose: game.Purpose{Answers: game.AnswerMakesBlocker, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 2, CreatureTokenToughness: 2, CreatureTokenKeywords: "vigilance"},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.DiscardACard()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.CreateToken{
					Controller: item.Controller,
					Template:   effects.TokenCard("2/2 white and blue Knight with vigilance"),
					N:          1,
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

// b28ChivalricAllianceLabel is the trigger's stack label.
const b28ChivalricAllianceLabel = "Chivalric Alliance — you attacked with two or more creatures: draw a card"
