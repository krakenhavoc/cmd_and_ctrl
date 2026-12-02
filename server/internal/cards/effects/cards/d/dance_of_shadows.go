package cardsd

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dance of Shadows — Sorcery — Arcane {3}{B}{B} (Champions of Kamigawa, S82
// #5603):
//
//	"Creatures you control get +1/+0 and gain fear until end of turn."
//
// The set is the creatures its controller has as it resolves (CR 611.2c): a
// creature that arrives later gets nothing. One effect, one timestamp, so the
// bonus and the keyword are a single until-end-of-turn record (Ajani
// Unrelenting's +1/+0 and haste).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "67758f9f-4c5a-444b-957c-3a801bdb7eba",
		Name:         "Dance of Shadows",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.UntilEndOfTurn(ctx, uuid.Nil, effects.And(effects.Creature(), effects.YouControl()),
				"Dance of Shadows — +1/+0 and fear", game.ModifyPTMod(1, 0), game.AddKeywordsMod("fear"))
		},
	})
}
