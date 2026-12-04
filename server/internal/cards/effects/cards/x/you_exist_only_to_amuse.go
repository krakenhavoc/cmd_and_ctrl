package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// You Exist Only to Amuse — Scheme (Duskmourn Commander, GAP7 batch f217,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, choose one. If you control six or
//	 more lands, choose both instead.
//	 • Create three 1/1 red Devil creature tokens with "When this token dies,
//	   it deals 1 damage to any target."
//	 • Until your next turn, creatures your opponents control have base power
//	   and toughness 1/1 and lose all abilities."
//
// A modal triggered ability (CR 700.2, 603.3c). "Choose both instead" is
// InsteadIf: the land count is read as the modes are chosen as the ability
// goes on the stack, and with it met one bullet is no longer an answer. The
// Devils are Spiked Corridor's printed token. The second bullet fixes the set
// of creatures the archenemy's opponents control as it resolves (CR 611.2c)
// and gives each base 1/1 and no abilities until the archenemy's next turn
// begins (counters and anthems still apply on top). With both chosen the
// bullets run in printed order, so the new Devils are the archenemy's own and
// are not touched.
//
// No simplification.
func init() {
	const name = "You Exist Only to Amuse"
	modes := effects.ChooseOne(
		effects.ModeWithPurpose(effects.ModeDoing("Create three 1/1 red Devil creature tokens with \"When this token dies, it deals 1 damage to any target.\"", nil,
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
					Controller: item.Controller,
					Source:     item.SourceCardID,
					Groups:     []game.TokenGroup{{Template: ctx.TextToken(effects.DevilToken()), Count: 3}},
				}, game.KeyedTail{})
			}), game.Purpose{Tokens: 3, CreatureTokens: 3}),
		effects.ModeDoing("Until your next turn, creatures your opponents control have base power and toughness 1/1 and lose all abilities.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.F217OpponentsCreaturesBecomeVanilla1x1(ctx, name+" — base power and toughness 1/1 and lose all abilities until your next turn")
			}),
	).InsteadIf(2, youExistOnlyToAmuseSixLands)
	effects.Register(effects.Spec{
		OracleID:     "def8c0a9-ccf9-46e6-9027-6c841a0e146a",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.F215WithModes(effects.WhenYouSetThisSchemeInMotion(name+" — choose one (both with six or more lands)",
				func(*game.Game, *game.StackItem) error { return nil }), modes),
		},
	})
}

// youExistOnlyToAmuseSixLands is "If you control six or more lands": the
// chooser's lands as the modes are chosen.
var youExistOnlyToAmuseSixLands = game.ModeCondition("you-control-six-or-more-lands", func(g *game.Game, chooser uuid.UUID) bool {
	return effects.F217ControlsSixOrMoreLands(g, chooser)
})
