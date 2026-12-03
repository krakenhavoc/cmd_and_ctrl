package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ambergris, Agent of Destruction — Legendary Creature — Dwarf Cleric
// {2}{R}{R}, 4/3 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f085, #6479):
//
//	"Haste
//	 Whenever Ambergris, Agent of Destruction attacks, you may discard your hand
//	 and draw two cards. If you do, Ambergris deals X damage to each opponent,
//	 where X is the number of cards you've discarded this turn."
//
// A keyed yes/no discards the whole hand, draws two, then reads X off the
// turn's discard tally once, counting cards discarded earlier in the turn too,
// and deals that much damage from Ambergris to each opponent (a source that has
// left deals it as last known, CR 608.2h). No cards discarded this turn deals
// nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e8700eb2-881c-45f7-8ff4-760cfa5edea5",
		Name:            "Ambergris, Agent of Destruction",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Ambergris, Agent of Destruction — you may discard your hand and draw two cards; if you do, it deals X damage to each opponent",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayChoice{
						Question: "Ambergris, Agent of Destruction — discard your hand and draw two cards?",
						YesLabel: "Discard and draw two",
						NoLabel:  "Keep your hand",
						Then:     ambergrisDestructionYes,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// ambergrisDestructionYes is the yes. An on-disk key: never renamed, never reused.
var ambergrisDestructionYes = effects.MayYes("confirm/ambergris-agent-of-destruction", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	if err := effects.DiscardHandThenDraw(ctx, r.Chooser, 2); err != nil {
		return err
	}
	return effects.DamageToEachOpponent(ctx.Game, ctx.Item, effects.CardsDiscardedThisTurn(ctx, r.Chooser))
})
