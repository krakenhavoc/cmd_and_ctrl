package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Coalition Construct — Artifact Creature — Construct {3}, 2/2 (Alchemy:
// Dominaria United, S82 GAP7 f119, #6479):
//
//	"As Coalition Construct enters, choose a creature type.
//	 Coalition Construct is the chosen type in addition to its other types.
//	 When Coalition Construct enters, other creatures you control of the chosen
//	 type and creature cards of that type in your hand perpetually get +1/+1."
//
// The type is chosen as it enters (and is its own type from then on). The
// trigger changes each other creature of the type you control on the
// battlefield and each creature card of the type in your hand as it resolves
// (S7-04).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "35ec9885-0a2c-428d-a98c-9695127f5665",
		Name:         "Coalition Construct",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseCreatureTypeAsEnters("Coalition Construct"),
		Static:       []game.StaticAbility{effects.IsAlsoTheChosenType()},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Coalition Construct — other creatures you control of the chosen type and creature cards of that type in your hand perpetually get +1/+1",
				func(g *game.Game, item *game.StackItem) error {
					tribe := effects.TheChosenType(effects.NewContext(g, item))
					if tribe == "" {
						return nil
					}
					ctx := effects.NewContext(g, item)
					var ids []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == item.Controller && c.InstanceID != item.SourceCardID && c.IsCreature() && c.HasSubtype(tribe) {
							ids = append(ids, c.InstanceID)
						}
					}
					if p := g.PlayerByIDForEffect(item.Controller); p != nil && p.Hand != nil {
						for _, c := range p.Hand.Cards {
							if c.IsCreature() && c.HasSubtype(tribe) {
								ids = append(ids, c.InstanceID)
							}
						}
					}
					for _, id := range ids {
						if err := effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 1)); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
