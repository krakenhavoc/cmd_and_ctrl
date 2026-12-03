package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Forgotten Place — Land — Locus Sphere (Unknown Event, S82 gap7 batch
// f074, #6479):
//
//	"The Forgotten Place enters the battlefield tapped.
//	 {T}: Add {C}.
//	 {2}, {T}, Sacrifice The Forgotten Place: Draw a card for each Locus
//	 and/or Sphere in your graveyard."
//
// The sacrifice is a cost (CR 602.2b), so The Forgotten Place is already in
// the graveyard, and counts itself, when the ability resolves. The count is
// read as it resolves and a card that is both a Locus and a Sphere counts
// once.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "95f1d111-3798-488a-9589-134cf76783cf",
		Name:         "The Forgotten Place",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{C}",
			Label:    "Add {C}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}, Sacrifice The Forgotten Place: Draw a card for each Locus and/or Sphere in your graveyard.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost(), effects.SacrificeThis()),
			Effect: effects.Do(effects.Instruction(func(ctx *effects.Context) error {
				p := ctx.Game.PlayerByIDForEffect(ctx.Controller())
				if p == nil || p.Graveyard == nil {
					return nil
				}
				n := 0
				for i := range p.Graveyard.Cards {
					if c := &p.Graveyard.Cards[i]; c.HasSubtype("Locus") || c.HasSubtype("Sphere") {
						n++
					}
				}
				return effects.DrawCards{N: n}.Apply(ctx)
			})),
		}},
	})
}
