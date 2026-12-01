package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Novijen, Heart of Progress — Land (Commander 2021, S82 older-set gap c005, #5504):
//
//	"{T}: Add {C}.
//	 {G}{U}, {T}: Put a +1/+1 counter on each creature that entered this turn."
//
// "Entered this turn" is the per-turn entry cell (B06EnteredThisTurn), as Ruins
// of Oran-Rief reads it; every creature on the battlefield counts, whoever
// controls it. The set is fixed as the ability resolves and each counter goes
// through AddCounter so doublers apply.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b3b5137d-0225-4dba-9231-d235ab0f137c",
		Name:         "Novijen, Heart of Progress",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{C}",
			Label:    "Add {C}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}{U}, {T}: Put a +1/+1 counter on each creature that entered this turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.Plus(effects.ManaCost("{G}{U}"), effects.TapCost()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				var ids []uuid.UUID
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.IsCreature() && effects.B06EnteredThisTurn(g, c.InstanceID) {
						ids = append(ids, c.InstanceID)
					}
				}
				for _, id := range ids {
					if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneBattlefield {
						continue
					}
					if err := (effects.AddCounter{Target: id, Kind: "+1/+1", N: 1}).Apply(ctx.AsGroupMember()); err != nil {
						return err
					}
				}
				return nil
			},
		}},
	})
}
