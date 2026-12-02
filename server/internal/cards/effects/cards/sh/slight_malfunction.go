package cardssh

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Slight Malfunction — Sorcery {1}{R} (Unfinity, S82 gap7 f025):
//
//	"Choose one —
//	 • Destroy target artifact.
//	 • Roll a six-sided die. When you do, Slight Malfunction deals 1 damage
//	   to each of up to X target creatures, where X is the result."
//
// The second bullet rolls with no target at all; "when you do" is a CR
// 603.12 reflexive trigger made once the die has settled, so its up-to-X
// targets are chosen as it goes on the stack (CR 603.3d), after the roll is
// known. X is carried as the trigger's Params.Amount and the clause is
// rebuilt from it on a restore. The die is rolled with the spell on the
// stack: a result above the number of creatures just hits them all.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d1f36c19-ef39-4204-b126-8ea051bde0d2",
		Name:         "Slight Malfunction",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Modes: effects.ChooseOne(
			effects.ModeDoing("Destroy target artifact.", effects.TargetPermanent("target artifact", effects.Artifact()),
				func(_ *game.StackItem, ctx *effects.Context, occ int) error {
					for _, t := range ctx.ModeTargets(occ) {
						if ctx.IsTargetLegal(t) {
							return effects.DestroyTarget{Target: t.ID}.Apply(ctx)
						}
					}
					return nil
				}),
			effects.ModeDoing("Roll a six-sided die. When you do, Slight Malfunction deals 1 damage to each of up to X target creatures, where X is the result.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.RollDice{Sides: 6, N: 1, Then: slightMalfunctionRolled}.Apply(ctx)
				}),
		),
	})
}

// slightMalfunctionRolled makes the reflexive trigger once the die has
// settled. An on-disk key.
var slightMalfunctionRolled = effects.CardTail("dice/slight-malfunction-rolled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	x := effects.DiceResult(o)
	if x < 1 {
		return nil
	}
	return effects.ReflexiveTrigger{
		Label:  "Slight Malfunction — 1 damage to each of up to X target creatures",
		Body:   slightMalfunctionDamageBody,
		Params: game.EffectParams{Amount: x},
	}.Apply(ctx)
})

// slightMalfunctionDamageBody is the reflexive half: 1 damage to each target
// that is still legal. The clause is "up to X target creatures", X
// Params.Amount.
var slightMalfunctionDamageBody = game.ReflexiveBody("slight-malfunction/damage", effects.SimpleBody(slightMalfunctionDamage),
	func(_ uuid.UUID, p game.EffectParams) *game.TargetSpec {
		return effects.TargetCreature("up to "+strconv.Itoa(p.Amount)+" target creatures").WithCount(0, p.Amount)
	})

func slightMalfunctionDamage(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	// "1 damage to each of up to X target creatures" is one instance of damage.
	return g.DamageInstanceForEffect(func() error {
		for _, t := range ctx.LegalTargets() {
			if t.Kind != game.TargetCard {
				continue
			}
			if err := (effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: 1}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}
