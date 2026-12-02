package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Quicksilver Dragon — Creature — Dragon {4}{U}{U}, 5/5 (Onslaught, S82 gap batch
// d048, #5610):
//
//	"Flying
//	 {U}: If target spell has only one target and that target is this creature, change
//	 that spell's target to another creature.
//	 Morph {4}{U}"
//
// Silver Wyvern's retarget (CR 115.7) with the condition read as the ability
// resolves rather than as a targeting restriction: the ability targets any spell, and
// only a spell that still has exactly one target, that target being this Dragon, is
// changed. The new target is another creature, legal for the spell (CR 115.7a) and
// chosen by the ability's controller; a spell with no other legal creature keeps its
// target. Morph is the keyword's face-down cast for {3} and the {4}{U} turn-up.
//
// No simplification.
func init() {
	const name = "Quicksilver Dragon"
	effects.Register(effects.Spec{
		OracleID:         "f9701c1f-66c7-4ac7-8106-074d6f557ad6",
		Name:             name,
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"flying"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{4}{U}")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}: If target spell has only one target and that target is this creature, change that spell's target to another creature.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive},
			Cost:    effects.ManaCost("{U}"),
			Targets: effects.TargetSpell("target spell"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range item.Targets {
					if t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
						continue
					}
					if !effects.SourceIsStillThisPermanent(g, item) || g.StackItemTargetCountForEffect(t.ID) != 1 {
						return nil
					}
					spell := g.StackItemForEffect(t.ID)
					if spell == nil {
						return nil
					}
					only := false
					for _, st := range spell.AllTargets() {
						if st.Kind == game.TargetCard && st.ID == item.SourceCardID {
							only = true
						}
					}
					if !only {
						return nil
					}
					return effects.ChangeTargets{
						StackID:           t.ID,
						Policy:            game.RetargetChangeOne,
						Reason:            name + " — choose another creature as the new target",
						NewTargetCreature: true,
					}.Apply(ctx)
				}
				return nil
			},
		}},
	})
}
