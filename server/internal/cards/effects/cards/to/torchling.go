package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Torchling — Creature — Shapeshifter {3}{R}{R}, 3/3 (Planar Chaos, S82, #5595):
//
//	"{R}: Untap this creature.
//	 {R}: Target creature blocks this creature this turn if able.
//	 {R}: Change the target of target spell that targets only this creature.
//	 {1}: This creature gets +1/-1 until end of turn.
//	 {1}: This creature gets -1/+1 until end of turn."
//
// Five rows. The untap is Fain's; the forced block is the attacker-keyed
// "blocks this creature if able" (BlocksAttackerUntilEOT, CR 509.1c) with the
// Torchling named as the attacker; the redirect is Silver Wyvern's "targets
// only this creature" (ItemTargetsOnlySource) on a spell, changing one target
// (CR 115.7a); the two pumps are Firebreathing's shape.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "769748a8-d861-46f9-8fcd-18c3f0585bd6",
		Name:         "Torchling",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				UntapSelf: true,
				Label:     "{R}: Untap this creature.",
				Purpose:   game.Purpose{Answers: game.AnswerValue},
				Cost:      effects.ManaCost("{R}"),
				Effect:    effects.B31UntapSelf,
			},
			{
				Label:   "{R}: Target creature blocks this creature this turn if able.",
				Purpose: game.Purpose{Answers: game.AnswerMakesBlocker},
				Cost:    effects.ManaCost("{R}"),
				Targets: effects.TargetCreature("target creature"),
				Effect:  effects.OldD085TargetBlocksThis("Torchling — blocks it if able"),
			},
			{
				Label:   "{R}: Change the target of target spell that targets only this creature.",
				Purpose: game.Purpose{Answers: game.AnswerSurvive},
				Cost:    effects.ManaCost("{R}"),
				Targets: effects.OldD085SpellTargetingOnlyThis(),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range item.Targets {
						if t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
							continue
						}
						return effects.ChangeTargets{
							StackID: t.ID,
							Policy:  game.RetargetChangeOne,
							Reason:  "Torchling — change the target",
						}.Apply(ctx)
					}
					return nil
				},
			},
			{
				Label:   "{1}: This creature gets +1/-1 until end of turn.",
				Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1, Toughness: -1}},
				Cost:    effects.ManaCost("{1}"),
				Effect:  effects.ThisGetsUntilEndOfTurn(1, -1, "Torchling — +1/-1 until end of turn"),
			},
			{
				Label:   "{1}: This creature gets -1/+1 until end of turn.",
				Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: -1, Toughness: 1}},
				Cost:    effects.ManaCost("{1}"),
				Effect:  effects.ThisGetsUntilEndOfTurn(-1, 1, "Torchling — -1/+1 until end of turn"),
			},
		},
	})
}
