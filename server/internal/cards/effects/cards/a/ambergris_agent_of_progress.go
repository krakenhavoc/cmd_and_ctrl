package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ambergris, Agent of Progress — Legendary Creature — Dwarf Cleric {2}{U}{R},
// 4/3 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f085, #6479):
//
//	"Haste
//	 Whenever Ambergris, Agent of Progress attacks, you may discard your hand and
//	 draw three cards."
//
// Vaultguard Trooper's keyed yes/no: a yes discards the whole hand and then
// draws three.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "f1bcc02f-c57e-4472-b3fa-9869a0a3e9f1",
		Name:            "Ambergris, Agent of Progress",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Ambergris, Agent of Progress — you may discard your hand and draw three cards",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayChoice{
						Question: "Ambergris, Agent of Progress — discard your hand and draw three cards?",
						YesLabel: "Discard and draw three",
						NoLabel:  "Keep your hand",
						Then:     ambergrisProgressYes,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// ambergrisProgressYes is the yes. An on-disk key: never renamed, never reused.
var ambergrisProgressYes = effects.MayYes("confirm/ambergris-agent-of-progress", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	return effects.DiscardHandThenDraw(ctx, r.Chooser, 3)
})
