package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ransack, the Lab — Sorcery {1}{B} (Unknown Event playtest):
//
//	"Spell commander
//	 Look at the top three cards of your library. Put one of them into your hand and the rest into your graveyard."
//
// "Spell commander (This card can be your commander. In Limited, it can partner like other monocolored legends.)": a deck-construction
// clause the deck checker reads off the oracle text (deck/commander_variants.go, S7-22); in the game the card is an ordinary spell that is
// cast from the command zone with the commander tax and goes back there (CR 903.8, CR 903.9a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "440ab324-205f-4f53-a8cc-994f30aefd74",
		Name:         "Ransack, the Lab",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			player := ctx.Controller()
			return effects.TakeFromLibraryToHand{
				Player: player,
				Cards:  ctx.Game.LookAtTopOfLibraryForEffect(player, 3),
				Max:    1,
				Label:  "Ransack, the Lab — put one of them into your hand and the rest into your graveyard",
				Key:    ransackTheLabCommanderTake,
			}.Apply(ctx)
		},
	})
}

// ransackTheLabCommanderTake is the look's continuation: the rest into the graveyard
// (put there, not milled). An on-disk key.
var ransackTheLabCommanderTake = effects.RegisterTake("choose-cards/ransack-the-lab-commander-take",
	effects.TakeDef{Then: func(g *game.Game, res effects.TakeFromLibraryResult) error {
		return effects.TakeRestIntoGraveyard(g, res)
	}})
