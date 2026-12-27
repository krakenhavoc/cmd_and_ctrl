package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const kessigCagebreakersLabel = "Kessig Cagebreakers — a tapped and attacking Wolf for each creature card in your graveyard"

// Kessig Cagebreakers — Creature — Human Rogue {4}{G}, 3/4:
//
//	"Whenever this creature attacks, create a 2/2 green Wolf creature
//	 token that's tapped and attacking for each creature card in your
//	 graveyard."
//
// Hanweir Garrison's shape: the controller chooses what each token
// attacks, they were never declared as attackers (CR 508.4), and the
// graveyard is counted as the trigger resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d7407920-7596-497a-a135-b9343909a0cb",
		Name:         "Kessig Cagebreakers",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks(kessigCagebreakersLabel, func(g *game.Game, item *game.StackItem) error {
				return effects.TappedAttackingTokensOfYourChoice(effects.NewContext(g, item), "Kessig Cagebreakers",
					effects.TokenCard("2/2 green Wolf"), effects.CreatureCardsInGraveyard(g, item.Controller))
			}),
		},
	})
}
