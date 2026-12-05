package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ambergris, Agent of Law — Legendary Creature — Dwarf Cleric {2}{R}{W}, 4/3
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f085, #6479):
//
//	"Haste
//	 Whenever Ambergris, Agent of Law attacks, you may discard your hand and draw
//	 two cards. If you do, other creatures you control get +X/+X until end of
//	 turn, where X is the number of cards you've discarded this turn."
//
// A keyed yes/no discards the whole hand, draws two, then reads X off the
// turn's discard tally once. The creatures are the ones you control as it
// resolves, other than Ambergris, and the set is fixed then (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "52f1db63-3954-4f57-b9ea-edb9fc8b207d",
		Name:            "Ambergris, Agent of Law",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Ambergris, Agent of Law — you may discard your hand and draw two cards; if you do, other creatures you control get +X/+X until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayChoice{
						Question: "Ambergris, Agent of Law — discard your hand and draw two cards?",
						YesLabel: "Discard and draw two",
						NoLabel:  "Keep your hand",
						Then:     ambergrisLawYes,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// ambergrisLawYes is the yes. An on-disk key: never renamed, never reused.
var ambergrisLawYes = effects.MayYes("confirm/ambergris-agent-of-law", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	if err := effects.DiscardHandThenDraw(ctx, r.Chooser, 2); err != nil {
		return err
	}
	x := effects.CardsDiscardedThisTurn(ctx, r.Chooser)
	return effects.BoostUntilEOT{
		Match: effects.And(effects.Creature(), effects.YouControl(), effects.OtherThan(ctx.Item.SourceCardID)),
		Power: x, Toughness: x, Label: "Ambergris, Agent of Law — +X/+X",
	}.Apply(ctx)
})
