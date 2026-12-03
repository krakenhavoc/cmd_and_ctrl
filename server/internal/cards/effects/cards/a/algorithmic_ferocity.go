package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Algorithmic Ferocity — Sorcery {G} (Alchemy: Secrets of Strixhaven, S82 GAP7
// f099, #6479):
//
//	"Until end of turn, target creature you control gains indestructible and
//	 gets +1/+0 for each card in your hand with mana value 4 or greater. Then
//	 it fights target creature an opponent controls."
//
// Two targets, each judged again as the spell resolves (CR 608.2b): the
// creature you control gets the pump if it is still legal, with the bonus
// counted from your hand as the spell resolves, and then the shared fight
// runs between the two, which happens only if both are still legal (CR
// 701.14b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e373097a-4456-44a5-bcb9-1d2235c73bb6",
		Name:         "Algorithmic Ferocity",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets: effects.Clauses(
			effects.TargetCreature("target creature you control", effects.YouControl()),
			effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()),
		),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				t, ok := ctx.ClauseTarget(0)
				if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
					return nil
				}
				n := 0
				if p := ctx.Game.PlayerByIDForEffect(ctx.Controller()); p != nil {
					for _, c := range p.Hand.Cards {
						if c.ManaValue() >= 4 {
							n++
						}
					}
				}
				if err := (effects.GrantKeywordUntilEOT{Target: t.ID, Keywords: []string{"indestructible"},
					Label: "Algorithmic Ferocity — gains indestructible until end of turn"}).Apply(ctx); err != nil {
					return err
				}
				return effects.BoostUntilEOT{Target: t.ID, Power: n, Label: "Algorithmic Ferocity — +1/+0 for each card in your hand with mana value 4 or greater"}.Apply(ctx)
			}),
			effects.Instruction(effects.FightTargetClauses),
		),
	})
}
