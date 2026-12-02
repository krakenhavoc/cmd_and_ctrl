package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nantuko Mentor — Creature — Insect Druid {2}{G}, 1/1 (Odyssey, S82 gap batch
// d017, #5613):
//
//	"{2}{G}, {T}: Target creature gets +X/+X until end of turn, where X is that
//	 creature's power."
//
// X is the target's power as the ability resolves (CR 608.2h), counters and
// layers included (CurrentPower); a target that left is not pumped.
func init() {
	const label = "{2}{G}, {T}: Target creature gets +X/+X until end of turn, where X is that creature's power."
	effects.Register(effects.Spec{
		OracleID:     "b79378e7-99db-403f-8f63-4d71ebdb3f6c",
		Name:         "Nantuko Mentor",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   label,
			Cost:    effects.Plus(effects.ManaCost("{2}{G}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature"),
			Purpose: effects.ForTargets(game.TargetPurpose{Slot: 0, UntilEndOfTurn: game.TargetBenefit}),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := ctx.ClauseTarget(0)
				if !ok {
					return nil
				}
				c, ok := g.LookupCardForEffect(t.ID)
				if !ok {
					return nil
				}
				x := c.CurrentPower()
				return effects.BoostUntilEOT{Target: t.ID, Power: x, Toughness: x, Label: "Nantuko Mentor — +X/+X"}.Apply(ctx)
			},
		}},
	})
}
