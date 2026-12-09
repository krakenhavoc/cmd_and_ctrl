package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Echoing Decay — Instant {1}{B} (Darksteel, S82 OLD, #5605):
//
//	"Target creature and all other creatures with the same name as that creature
//	 get -2/-2 until end of turn."
//
// Bile Blight's body at -2/-2: the target is a real target, the others are not, and
// the set is read once as the spell resolves (CR 611.2c); a creature that enters
// later is not shrunk.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a1e46cc7-47da-4165-8c6b-f1cd2aa79aa5",
		Name:         "Echoing Decay",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.HarmUntilEOT(0, -2, -2)), game.AnswerRemove),
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			ctx = ctx.AsGroupMember()
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				for _, id := range effects.S82RprB17SameNameAsTarget(ctx.Game, t.ID) {
					c, ok := ctx.Game.LookupCardForEffect(id)
					if !ok || !c.IsCreature() {
						continue
					}
					if err := (effects.BoostUntilEOT{Target: id, Power: -2, Toughness: -2, Label: "Echoing Decay — -2/-2 until end of turn"}).Apply(ctx); err != nil {
						return err
					}
				}
				return nil
			}
			return nil
		},
	})
}
