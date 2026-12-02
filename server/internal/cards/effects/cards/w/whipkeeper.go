package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Whipkeeper — Creature — Dwarf {2}{R}{R}, 1/1 (Odyssey, #5613):
//
//	"{T}: This creature deals damage to target creature equal to the damage already
//	 dealt to it this turn."
//
// The amount is read as the ability resolves: the damage marked on the target
// creature (CR 120.3) at that moment, so damage dealt earlier this turn, including
// by other sources, counts and the new damage does not count itself. A creature
// with none takes none; the Whipkeeper is the damage's source, as it last existed
// if it has gone (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8c5a6c0e-53a3-4fc4-bb6e-c52f4d0e9490",
		Name:         "Whipkeeper",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: This creature deals damage to target creature equal to the damage already dealt to it this turn.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				c, ok := effects.BattlefieldCardForEffect(g, id)
				if !ok || c.DamageMarked <= 0 {
					return nil
				}
				return effects.DealDamage{Source: item.SourceCardID, Target: id, Amount: c.DamageMarked}.Apply(ctx)
			},
		}},
	})
}
