package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Temporal Firestorm — Sorcery {3}{R}{R}:
//
//	"Kicker {1}{W} and/or {1}{U} (You may pay an additional {1}{W}
//	 and/or {1}{U} as you cast this spell.)
//	 Choose up to X creatures and/or planeswalkers you control, where X
//	 is the number of times this spell was kicked. Those permanents
//	 phase out.
//	 Temporal Firestorm deals 5 damage to each creature and each
//	 planeswalker."
//
// Two kicker costs (CR 702.33b, #2153) that share one clause, so X is
// both counted together (CR 702.33d). The choice is made as the spell
// resolves and is not a target (a hexproof permanent can be chosen),
// so it is ChoosePermanents; the chosen permanents phase out together
// (CR 702.26) and the damage then goes to each creature and planeswalker
// still phased in (phased-out permanents are treated as though they do
// not exist, CR 702.26b), which is the point of the card. Unkicked it
// is a plain five-damage sweep and asks nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID: "a0f25ffa-0e53-4e38-8001-d595fd2c2045",
		Name:     "Temporal Firestorm",
		// ADR 0126 §6: the permanents phased out by the kicker are spared.
		Purpose:       game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 5, Partial: true}},
		Completeness:  effects.CompletenessFull,
		OptionalCosts: effects.Kickers("{1}{W}", "{1}{U}"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			x := ctx.KickedTimes()
			if x == 0 {
				return temporalFirestormDamage(ctx)
			}
			return effects.ChoosePermanents{
				Question: "Temporal Firestorm — choose up to X creatures and/or planeswalkers you control to phase out",
				Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
					var out []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == of && (c.IsCreature() || c.IsPlaneswalker()) {
							out = append(out, c.InstanceID)
						}
					}
					return out, 0, x
				},
				Keyed: temporalFirestormChosen,
			}.Apply(ctx)
		},
	})
}

// temporalFirestormChosen is the chosen permanents phasing out and then the
// damage, keyed (#4290).
var temporalFirestormChosen = effects.RegisterPermanentsPick("prompt-run/temporal-firestorm-phase-out", effects.PermanentsDef{
	Then: func(ctx *effects.Context, picked game.PromptedPicks) error {
		if err := (effects.PhaseOut{Targets: picked.Cards()}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
		return temporalFirestormDamage(ctx)
	},
})

// temporalFirestormDamage is "5 damage to each creature and each
// planeswalker", as one damage instance.
func temporalFirestormDamage(ctx *effects.Context) error {
	return effects.DamageEachMatching(ctx, effects.Or(effects.Creature(), effects.Planeswalker()), 5)
}
