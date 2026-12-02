package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sunflare Shaman — Creature — Elemental Shaman {1}{R}, 2/1 (Morningtide, S82 OLD, #5592):
//
//	"{1}{R}, {T}: This creature deals X damage to any target and X damage to
//	 itself, where X is the number of Elemental cards in your graveyard."
//
// X is counted once as the ability resolves (CR 608.2h) and both hits use it. A
// Shaman that has left the battlefield by then deals the damage it last could
// and has nothing to hurt (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0391691f-6708-481a-93a5-6677e6fa2ff3",
		Name:         "Sunflare Shaman",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{R}, {T}: This creature deals X damage to any target and X damage to itself, where X is the number of Elemental cards in your graveyard.",
			Cost:    effects.Plus(effects.ManaCost("{1}{R}"), effects.TapCost()),
			Targets: effects.TargetAny(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if len(item.Targets) == 0 {
					return nil
				}
				x := effects.ElementalCardsInGraveyard(g, item.Controller, g.TextReaderForEffect(item).TextSubtype("Elemental"))
				if x == 0 {
					return nil
				}
				if err := (effects.DealDamage{Source: item.SourceCardID, Target: item.Targets[0].ID, Amount: x}).Apply(ctx); err != nil {
					return err
				}
				return effects.DealDamage{Source: item.SourceCardID, Target: item.SourceCardID, Amount: x}.Apply(ctx)
			},
		}},
	})
}
