package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ambergris, Agent of Tyranny — Legendary Creature — Dwarf Cleric {2}{B}{R},
// 4/3 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f085, #6479):
//
//	"Haste
//	 Whenever Ambergris, Agent of Tyranny attacks, you may discard your hand and
//	 draw two cards. When you do, target creature an opponent controls gets
//	 -X/-X until end of turn, where X is the number of cards you've discarded
//	 this turn."
//
// A keyed yes/no discards the whole hand and draws two; a yes always makes the
// CR 603.12 reflexive trigger, whose target is chosen as it goes on the stack
// and whose X is read as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4b242289-b219-4eb1-b5d3-b92453091986",
		Name:            "Ambergris, Agent of Tyranny",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Ambergris, Agent of Tyranny — you may discard your hand and draw two cards; when you do, target creature an opponent controls gets -X/-X until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayChoice{
						Question: "Ambergris, Agent of Tyranny — discard your hand and draw two cards?",
						YesLabel: "Discard and draw two",
						NoLabel:  "Keep your hand",
						Then:     ambergrisTyrannyYes,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// ambergrisTyrannyYes is the yes. An on-disk key: never renamed, never reused.
var ambergrisTyrannyYes = effects.MayYes("confirm/ambergris-agent-of-tyranny", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	if err := effects.DiscardHandThenDraw(ctx, r.Chooser, 2); err != nil {
		return err
	}
	return effects.WhenYouDo("Ambergris, Agent of Tyranny — target creature an opponent controls gets -X/-X until end of turn",
		ambergrisTyrannyShrink).Apply(ctx)
})

// ambergrisTyrannyShrink is the reflexive trigger. An on-disk key: never
// renamed, never reused.
var ambergrisTyrannyShrink = game.ReflexiveBody("ambergris-agent-of-tyranny/shrink",
	func(g *game.Game, item *game.StackItem, _ game.EffectParams) error {
		ctx := effects.NewContext(g, item)
		target, ok := effects.B16FirstLegalTargetCard(ctx)
		if !ok {
			return nil
		}
		x := effects.CardsDiscardedThisTurn(ctx, item.Controller)
		return effects.BoostUntilEOT{Target: target, Power: -x, Toughness: -x, Label: "Ambergris, Agent of Tyranny — -X/-X"}.Apply(ctx)
	},
	effects.ConstTargets(func() *game.TargetSpec {
		return effects.TargetCreature("target creature an opponent controls", effects.OpponentControls())
	}))
