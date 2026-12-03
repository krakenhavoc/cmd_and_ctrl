package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Now I Know My ABC's — Enchantment {1}{U}{U} (Unhinged, S82 f162, #6479):
//
//	"At the beginning of your upkeep, if you control permanents with names
//	 that include all twenty-six letters of the English alphabet, you win the
//	 game."
//
// An intervening "if" (CR 603.4), read as the upkeep begins and again as the
// ability resolves: the names of the permanents you control, taken together,
// have every letter A to Z in them (case ignored; the letters of the Latin
// alphabet only, so an accented letter is not its plain one).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6e3ffce2-9bdd-4af6-adf5-3788a3e13a52",
		Name:         "Now I Know My ABC's",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.Actor == source.Controller && controlsAllTwentySixLetters(g, source.Controller)
			}, "Now I Know My ABC's — if you control permanents with names that include all twenty-six letters, you win the game",
				func(g *game.Game, item *game.StackItem) error {
					if !controlsAllTwentySixLetters(g, item.Controller) {
						return nil
					}
					return effects.WinTheGame{Player: item.Controller}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

func controlsAllTwentySixLetters(g *game.Game, you uuid.UUID) bool {
	var names []string
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == you {
			names = append(names, c.Effective().Name)
		}
	}
	return effects.DistinctEnglishLettersIn(names...) == 26
}
