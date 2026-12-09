package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Transcantation — {1}{R} Instant (Mystery Booster 2 playtest):
//
//	"Target instant or sorcery spell becomes a copy of Lightning Bolt. Its
//	 controller may choose new targets for it."
//
// Seam S11-02 (ADR 0238): the target spell becomes the catalog Lightning
// Bolt where it is on the stack (game.SpellBecomesCatalogCardForEffect):
// its name, cost, type, target clause and resolution are Lightning Bolt's,
// its modes and X are dropped, and the target it had stays in Lightning
// Bolt's one slot (CR 707.10c, 115.7d). Its controller is then asked
// whether to choose a new target. The card goes to its owner's graveyard as
// itself (CR 400.7). A target spell gone by resolution changes nothing
// (CR 608.2b).
//
// No simplifications.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0855d618-4bfb-4536-8ffa-b61dc56c270f",
		Name:         "Transcantation",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetInstantOrSorcerySpell("target instant or sorcery spell"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			for _, id := range effects.LegalTargetCards(item, ctx.Game) {
				ctx.Game.SpellBecomesCatalogCardForEffect(id, transcantationBolt, true, item.SourceCardID,
					"Transcantation — you may choose a new target for Lightning Bolt")
			}
			return nil
		},
	})
}

// transcantationBolt is Lightning Bolt's oracle ID.
const transcantationBolt = "4457ed35-7c10-48c8-9776-456485fdf070"
