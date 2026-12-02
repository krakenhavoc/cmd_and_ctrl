package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wowzer, the Aspirational — Legendary Snow Creature — Wurm
// {C}{W}{U}{B}{R}{G}{S}, 10/10 (Mystery Booster 2 playtest, #5465):
//
//	"Whenever Wowzer, the Aspirational attacks, if you have an {E}, control a
//	 Blood, a Clue, a Food, a Map, a Powerstone, and a Treasure, are the
//	 monarch, and have the city's blessing and the initiative, you win the
//	 game."
//
// One attack trigger with an intervening "if" (CR 603.4): every clause is
// checked as the creature attacks and again as the trigger resolves. The
// energy is the player's counter (at least one), the six are permanents of
// those subtypes you control, and the win is the engine's WinTheGame.
//
// No simplification.
func init() {
	holds := func(g *game.Game, you uuid.UUID) bool {
		p := g.PlayerByIDForEffect(you)
		if p == nil || p.Energy < 1 {
			return false
		}
		for _, sub := range []string{"Blood", "Clue", "Food", "Map", "Powerstone", "Treasure"} {
			if !effects.B05ControlsSubtype(g, you, sub) {
				return false
			}
		}
		return effects.YoureTheMonarch(g, you) && effects.YouHaveTheCitysBlessing(g, you) && effects.YouHaveTheInitiative(g, you)
	}
	effects.Register(effects.Spec{
		OracleID:     "affbbc80-3224-4c4e-bc57-a31f966f929f",
		Name:         "Wowzer, the Aspirational",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(effects.CondBoard{
				Name: "you have an {E}, control a Blood, Clue, Food, Map, Powerstone and Treasure, are the monarch and have the city's blessing and the initiative",
				Test: func(ctx *effects.Context) bool { return holds(ctx.Game, ctx.Controller()) },
			}, effects.On(game.EventAttack, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
				return effects.ThisAttacked(ev, source, lki, g) && holds(g, source.Controller)
			}, "Wowzer — you win the game", effects.S82OldB626YouWinTheGame)),
		},
	})
}
