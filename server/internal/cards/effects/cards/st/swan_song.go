package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Swan Song — "Counter target enchantment, instant, or sorcery
// spell. Its controller creates a 2/2 blue Bird creature token
// with flying."
//
// Composition: CounterTarget → CreateToken (under the countered
// spell's controller).
//
// No simplification remains, and both notes that used to sit here
// outlived their fixes (corrected in the #338 sweep):
//
//   - The Bird's flying is real. WhiteBirdToken carries it on
//     Card.Keywords (S21 sub-PR 1).
//   - The "enchantment, instant, or sorcery" gate IS enforced. The
//     Targets clause below declares the predicate, which S20's
//     structured targeting checks at announce (CR 601.2c) and
//     re-checks on resolution (CR 608.2b).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8ddfc283-c9b4-41a5-af88-cf0068e986cc",
		Name:         "Swan Song",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, Counters: true, Returns: game.TargetReturn{CreatureTokens: 1, TokenPower: 2, TokenToughness: 2}})}, // #7977: its controller's 2/2 Bird; #4734: a counterspell (the enumerator reads the counter itself; remove, as sweep ruling 8's stack removal)
		Targets:      effects.TargetSpell("target enchantment, instant, or sorcery spell", effects.Or(effects.Enchantment(), effects.Instant(), effects.Sorcery())),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 {
				return nil
			}
			stackID := item.Targets[0].ID
			// Pull the countered spell's controller BEFORE CounterTarget
			// fires — the StackMeta entry is deleted by CounterTarget,
			// and we need the controller to route the token.
			var victim *game.StackItem
			if g := ctx.Game; g != nil {
				// StackMeta is a *game.Game field; reach via the public
				// FindCardZoneForEffect / side channel. Here we call into
				// the protocol-compatible helper directly.
				victim = g.StackItemForEffect(stackID)
			}
			if err := (effects.CounterTarget{StackID: stackID}).Apply(ctx); err != nil {
				return err
			}
			tokenOwner := ctx.Controller()
			if victim != nil {
				tokenOwner = victim.Controller
			}
			return effects.CreateToken{
				Controller: tokenOwner,
				Template:   effects.TokenCard("2/2 blue Bird with flying"),
				N:          1,
			}.Apply(ctx)
		},
	})
}
