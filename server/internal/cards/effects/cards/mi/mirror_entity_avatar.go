package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mirror Entity Avatar — Vanguard (MTGO Vanguard, hand +1, life -2):
//
//	"{X}: Choose a creature type. Until end of turn, creatures you control
//	 of the chosen type have base power and toughness X/X and gain all
//	 creature types."
//
// An activated ability of a vanguard, from its owner's command zone (CR
// 902.7, ADR 0232). The type is chosen as the ability resolves; the set of
// creatures is fixed then (CR 611.2c). X is the announced value, carried
// with the asking item. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a3b19bb9-57a4-4e5f-84b6-0d4d4707871e",
		Name:         "Mirror Entity Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}: Choose a creature type. Until end of turn, creatures you control of the chosen type have base power and toughness X/X and gain all creature types.",
			Zones:   effects.VanguardZone,
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.ManaCost("{X}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				effects.ChooseCreatureTypeTail(g, ctx.Controller(), ctx.Source(),
					"Mirror Entity Avatar — choose a creature type", ctx.ItemTail(mirrorEntityAvatarChosen))
				return nil
			},
		}},
	})
}

// mirrorEntityAvatarChosen is the rest of the ability, told the type. An
// on-disk key: never renamed, never reused.
var mirrorEntityAvatarChosen = effects.CreatureTypeChosen("creature-type/s82-f229-mirror-entity-avatar", func(ctx *effects.Context, t string, _ game.TailOutcome) error {
	x := ctx.X()
	return effects.UntilEndOfTurn(ctx, uuid.Nil, effects.And(effects.Creature(), effects.YouControl(), effects.HasSubtype(t)),
		"Mirror Entity Avatar — base power and toughness X/X and all creature types",
		game.SetBasePowerMod(x), game.SetBaseToughnessMod(x), game.AllCreatureTypesMod())
})
