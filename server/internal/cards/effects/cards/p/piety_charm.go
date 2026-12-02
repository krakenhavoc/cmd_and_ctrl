package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Piety Charm — Instant {W} (Onslaught, S82 gap batch d048, #5610):
//
//	"Choose one —
//	 • Destroy target Aura attached to a creature.
//	 • Target Soldier creature gets +2/+2 until end of turn.
//	 • Creatures you control gain vigilance until end of turn."
//
// Misery Charm's modal shape. The Aura is any Aura on the battlefield whose host is
// a creature, whoever controls either (Miracle Worker's read, host-checked at
// announce and again at resolution, CR 608.2b); the Soldier is any Soldier creature;
// the vigilance set is fixed as the spell resolves (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3d4ec57a-8541-42ed-9790-7933f96c8adf",
		Name:         "Piety Charm",
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeWithPurpose(effects.ModeDoing("Destroy target Aura attached to a creature.",
				effects.TargetPermanent("target Aura attached to a creature",
					effects.S82OldB862AuraAttachedTo(func(_ uuid.UUID, h game.Card) bool { return h.IsCreature() })),
				effects.DestroyTheModesTarget), game.Purpose{Answers: game.AnswerRemove}),
			effects.ModeWithPurpose(effects.ModeDoing("Target Soldier creature gets +2/+2 until end of turn.",
				effects.TargetCreature("target Soldier creature", effects.HasSubtype("Soldier")),
				effects.RfCreatureBModeTargetDoes(func(ctx *effects.Context, id uuid.UUID) error {
					return effects.BoostUntilEOT{Target: id, Power: 2, Toughness: 2, Label: "Piety Charm — +2/+2"}.Apply(ctx)
				})), effects.ForTargets(effects.BenefitUntilEOT(0, 2, 2))),
			effects.ModeWithPurpose(effects.ModeDoing("Creatures you control gain vigilance until end of turn.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.GrantKeywordUntilEOT{Match: effects.And(effects.Creature(), effects.YouControl()), Keywords: []string{"vigilance"},
						Label: "Piety Charm — vigilance"}.Apply(ctx)
				}), game.Purpose{Answers: game.AnswerCombatGrant}),
		),
	})
}
