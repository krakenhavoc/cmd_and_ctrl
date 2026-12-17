package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mirror Entity — Creature — Shapeshifter {2}{W}, 1/1:
//
//	"Changeling (This card is every creature type.)
//	 {X}: Until end of turn, creatures you control have base power
//	 and toughness X/X and gain all creature types."
//
// Changeling needs no catalog entry (deck import stamps it, S26).
// The activated ability is an {X} cost (`Soothsaying`'s shape) over
// two CR 611.2c effects folded into one `untilEndOfTurn` call: a base
// P/T SET (`SetBasePowerMod` / `SetBaseToughnessMod` — Layer 7b, not
// the Layer 7c pump `BoostUntilEOT` uses) and an all-creature-types
// grant (`AllCreatureTypesMod`), both snapshotted once against
// "creatures you control" at activation. X=0 is legal and turns the
// controller's board into a wall of 0/0s that die to the state-based
// action a moment later — the printed card, not a bug.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "17e905ca-c0bd-473d-95a7-e180ba5fea43",
		Name:         "Mirror Entity",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{{
			Label: "{X}: Until end of turn, creatures you control have base power and toughness X/X and gain all creature types.",
			// #6693: the team's X/X, which the bot prices creature by
			// creature (X less each one's power).
			Purpose: game.Purpose{Answers: game.AnswerPump, TeamBaseX: true},
			Cost:    effects.ManaCost("{X}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				x := ctx.X()
				return effects.UntilEndOfTurn(ctx, uuid.Nil, effects.And(effects.Creature(), effects.YouControl()),
					"Mirror Entity — base power and toughness X/X and all creature types",
					game.SetBasePowerMod(x), game.SetBaseToughnessMod(x), game.AllCreatureTypesMod())
			},
		}},
	})
}
