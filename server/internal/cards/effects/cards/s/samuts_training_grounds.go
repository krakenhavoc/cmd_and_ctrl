package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Samut's Training Grounds — Plane — Amonkhet (Unknown Event playtest, GAP7
// seam S7-02, #6479):
//
//	"Creature spells cost {1} less to cast.
//	 Creatures you control have haste.
//	 Whenever chaos ensues, until end of turn, creatures you control can't
//	 be blocked except by creatures with haste."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The cost
// reduction is every player's creature spells (Turri Island's shape). The
// chaos ability's set is locked as it resolves (CR 611.2c): each creature
// the planar controller controls then gets Gingerbrute's "can't be blocked
// this turn except by creatures with haste".
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "05d2936f-d81e-44d9-adcd-9affd0be2972",
		Name:         "Samut's Training Grounds",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Creature spells cost {1} less to cast.", effects.CreatureSpell()),
		},
		Static: []game.StaticAbility{effects.Labelled(effects.KeywordGrant(effects.CreaturesYouControl, "haste"), "Creatures you control have haste.")},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Samut's Training Grounds — creatures you control can't be blocked this turn except by creatures with haste",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, c := range effects.MatchingBattlefield(ctx, effects.And(effects.Creature(), effects.YouControl())) {
						if err := (effects.CantBeBlockedThisTurnExceptBy{
							Target:   c.InstanceID,
							Keywords: []string{"haste"},
							Text:     "creatures with haste",
							Label:    "Samut's Training Grounds — can't be blocked except by creatures with haste",
						}).Apply(ctx.AsGroupMember()); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
