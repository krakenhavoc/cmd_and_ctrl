package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Friarball — Sorcery {3}{W} (Mystery Booster 2 playtest):
//
//	"Create a 2/2 white Monk creature token.
//	 Coststorm (When you cast this spell, copy it for each different mana
//	 value among other spells and lands you've played this turn.)"
//
// Coststorm is effects.Coststorm (coststorm.go): storm's cast trigger
// counting the different mana values among the other spells you cast
// this turn and the lands you played (mana value 0), read as it
// resolves. Each copy makes a Monk.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "141fb212-6115-4590-8807-5f2c1af091d2",
		Name:         "Friarball",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
		Triggered:    []game.TriggeredAbility{effects.Coststorm()},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.CreateToken{Controller: ctx.Controller(), Template: effects.TokenCard("2/2 white Monk"), N: 1}.Apply(ctx)
		},
	})
}
