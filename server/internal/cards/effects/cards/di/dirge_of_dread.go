package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dirge of Dread — Sorcery {2}{B} (Commander 2013, S82 gap batch c016, #5560):
//
//	"All creatures gain fear until end of turn.
//	 Cycling {1}{B} ({1}{B}, Discard this card: Draw a card.)
//	 When you cycle this card, you may have target creature gain fear until end
//	 of turn."
//
// The spell is Overrun's mass grant: the creatures on the battlefield as it
// resolves, whoever controls them, gain fear (CR 611.2c). Cycling is the keyword's
// cost; the cycling trigger is optional and targeted, put on the stack as the
// card is cycled (Solar Blast's shape), and gives the one creature fear.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "be7b16ef-32aa-40d5-b287-c5e79d52d6b9",
		Name:         "Dirge of Dread",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerCombatGrant},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.GrantKeywordUntilEOT{Match: effects.Creature(), Keywords: []string{"fear"}, Label: "Dirge of Dread — all creatures gain fear"}.Apply(ctx)
		},
		Activated: []effects.ActivatedAbility{effects.Cycling("{1}{B}")},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(
				effects.Optional(
					effects.InGraveyard(effects.On(game.EventCycle, effects.Self, "Dirge of Dread — cycled: you may have target creature gain fear until end of turn",
						effects.FirstTargetGainsUntilEndOfTurn(0, "Dirge of Dread — fear until end of turn", "fear"))),
					"Dirge of Dread — have target creature gain fear until end of turn?"),
				effects.TargetCreature("target creature")), effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "fear"))),
		},
	})
}
