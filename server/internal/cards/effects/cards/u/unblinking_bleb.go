package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Unblinking Bleb — Creature — Illusion {3}{U}, 1/3 (Future Sight, #5594):
//
//	"Morph {2}{U}
//	 Whenever this creature or another permanent is turned face up, you may
//	 scry 2."
//
// A trigger on any permanent turned face up, whoever controls it (Alpha
// Status's read of the event), this creature included: turned face up it has
// its abilities, so it sees its own flip (CR 708.2a). Face down it has no
// abilities, so it sees nobody else's. The scry is optional, asked as a
// confirm (Eager Construct's); a yes scries 2.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "f6dec1e0-148a-4742-815f-56806305897d",
		Name:             "Unblinking Bleb",
		Completeness:     effects.CompletenessFull,
		Purpose:          game.Purpose{Scry: 2},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{2}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventTurnedFaceUp, effects.OldD025APermanentWasTurnedFaceUp,
				"Unblinking Bleb — you may scry 2", func(g *game.Game, item *game.StackItem) error {
					return effects.MayChoice{
						Player:   item.Controller,
						Question: "Unblinking Bleb — scry 2?",
						Then:     unblinkingBlebAnswer,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// unblinkingBlebAnswer is the answer to "scry 2?": a yes scries 2. Keyed.
var unblinkingBlebAnswer = effects.MayAnswer("confirm/unblinking-bleb-scry", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	if !r.Accepted {
		return nil
	}
	return effects.Scry{Player: r.Chooser, N: 2}.Apply(ctx)
})
