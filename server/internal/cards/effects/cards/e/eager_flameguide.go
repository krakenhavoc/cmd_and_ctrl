package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Eager Flameguide — Enchantment Creature — Raccoon Glimmer {2}{R}, 3/3
// (Alchemy: Duskmourn, S82 GAP7 f094, #6479):
//
//	"When Eager Flameguide enters, add {C}{C}{C}. Spend this mana only to
//	 cast creature spells.
//	 When Eager Flameguide dies, exile the top two cards of your library.
//	 Until the end of your next turn, you may cast creature spells from
//	 among the exiled cards."
//
// The mana carries Somberwald Sage's "only to cast creature spells"
// restriction and empties with the step as any mana does. The death trigger
// is Reckless Impulse's exile with a window to the end of the controller's
// next turn (ADR 0063), narrowed to creature spells (a land among them
// can't be cast, and a noncreature spell is refused).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "92fece5c-e370-4dbc-9ce8-86d9c096bd86",
		Name:         "Eager Flameguide",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Eager Flameguide — add {C}{C}{C}; spend this mana only to cast creature spells",
				effects.Do(effects.AddMana{Produced: "{C}{C}{C}", Restrictions: []string{effects.ManaRestrictCast, effects.ManaRestrictType("Creature")}})),
			effects.WhenThisDies("Eager Flameguide — exile the top two cards of your library; until the end of your next turn, you may cast creature spells from among them",
				func(g *game.Game, item *game.StackItem) error {
					_, err := g.ExileTopWithPermissionForEffect(item.Controller, item.Controller, 2, game.CastPermission{
						Duration:   g.UntilEndOfYourNextTurnDuration(item.Controller),
						CastOnly:   true,
						Filter:     game.PermissionFilter{CreatureOnly: true},
						Source:     item.SourceCardID,
						SourceName: "Eager Flameguide",
						Label:      "Eager Flameguide — cast a creature spell from among the exiled cards",
					})
					return err
				}),
		},
	})
}
