package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mistform Warchief — Creature — Illusion {2}{U}, 1/3 (Scourge, S82 older-set
// gap d028, #5608):
//
//	"Creature spells you cast that share a creature type with this creature
//	 cost {1} less to cast.
//	 {T}: This creature becomes the creature type of your choice until end of
//	 turn."
//
// A cost reduction on your creature spells that share a creature type with the
// Warchief as it stands (a changeling shares with every typed creature, CR
// 702.73a), and an activated ability that asks for a creature type as it
// resolves and replaces the Warchief's creature types with it until end of turn
// (Wild Shape's SetCreatureTypesMod).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "97f1ac0d-a3a6-46d8-ae99-b17b636fe47c",
		Name:         "Mistform Warchief",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Creature spells you cast that share a creature type with this creature cost {1} less to cast.",
				effects.YourSpell(), effects.CreatureSpell(),
				func(q game.CostQuery) bool { return game.SharesCreatureType(&q.Card, &q.Source) }),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: This creature becomes the creature type of your choice until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.TapCost(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				effects.ChooseCreatureTypeTail(g, item.Controller, item.SourceCardID,
					"Mistform Warchief — choose a creature type", ctx.ItemTail(mistformWarchiefTypeChosen))
				return nil
			},
		}},
	})
}

// mistformWarchiefTypeChosen makes the Warchief the chosen type until end of
// turn. An on-disk key: never renamed, never reused.
var mistformWarchiefTypeChosen = effects.CreatureTypeChosen("then/mistform-warchief-type-chosen",
	func(ctx *effects.Context, t string, _ game.TailOutcome) error {
		if !effects.OnBattlefield(ctx.Game, ctx.Source()) || effects.SourceIsNewObject(ctx.Game, ctx.Item) {
			return nil
		}
		return effects.UntilEndOfTurn(ctx, ctx.Source(), nil, "Mistform Warchief — becomes the chosen creature type",
			game.SetCreatureTypesMod(t))
	})
