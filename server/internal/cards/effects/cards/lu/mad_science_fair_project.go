package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mad Science Fair Project — Artifact {3} (Unstable, S82 gap7 f027):
//
//	"{T}: Roll a six-sided die. On a 3 or lower, target player adds {C}.
//	 Otherwise, that player adds one mana of any color they choose."
//
// It has a target, so it is not a mana ability (CR 605.1a): it goes on the
// stack, the die is rolled as it resolves, and the targeted player (not
// necessarily its controller) adds the mana and makes the colour choice.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "da3f2cd9-50d1-4d30-867e-3e6400d6ca62",
		Name:         "Mad Science Fair Project",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Roll a six-sided die. On a 3 or lower, target player adds {C}. Otherwise, that player adds one mana of any color they choose.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetPlayer("target player"),
			Effect:  effects.Do(effects.RollDice{Sides: 6, N: 1, Then: madScienceFairProjectRolled}),
		}},
	})
}

// madScienceFairProjectRolled adds the mana for the targeted player. An
// on-disk key.
var madScienceFairProjectRolled = effects.CardTail("dice/mad-science-fair-project-mana", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetPlayer {
			continue
		}
		produced := "{W|U|B|R|G}"
		if effects.DiceResult(o) <= 3 {
			produced = "{C}"
		}
		return effects.AddMana{Player: t.ID, Produced: produced}.Apply(ctx)
	}
	return nil
})
