package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// I Call for Slaughter — Scheme (Duskmourn Commander, GAP7 batch f215, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, create three 1/1 red Devil creature
//	 tokens with "When this token dies, it deals 1 damage to any target."
//	 They gain haste until end of turn. If a source you control would deal
//	 damage this turn, it deals that much damage plus 1 instead."
//
// The Devils are Spiked Corridor's printed token, made by one keyed creation
// whose tail gives the tokens that landed haste until end of turn. The last
// sentence is a turn-long replacement (CR 614.1a) over every source the
// archenemy controls as the damage would be dealt, to any recipient (The
// Flame of Keld's addition with "a source you control").
//
// No simplification.
func init() {
	const name = "I Call for Slaughter"
	effects.Register(effects.Spec{
		OracleID:     "1b84f43e-88dd-4a9b-ab3d-d707a0f40f3b",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("I Call for Slaughter — create three 1/1 red Devils with haste until end of turn; your sources deal 1 more damage this turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					g.AddDamageForEffect(game.DamageAddition{
						EffectSource: item.SourceCardID,
						Controller:   item.Controller,
						Amount:       1,
						Sources:      game.DamageSourcesYours,
						Recipients:   game.DamageRecipientsAny,
						Label:        name,
					})
					return g.CreateTokensKeyedForEffect(game.TokenCreation{
						Controller: item.Controller,
						Source:     item.SourceCardID,
						Groups:     []game.TokenGroup{{Template: ctx.TextToken(effects.DevilToken()), Count: 3}},
					}, effects.WithWord(ctx.ItemTail(effects.ThenCreatedGainKeywordUntilEOT), "haste"))
				}),
		},
	})
}
