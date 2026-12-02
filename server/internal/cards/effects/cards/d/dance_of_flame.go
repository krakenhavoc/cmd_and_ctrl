package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dance of Flame — Enchantment, no mana cost (Face the Hydra / Battle the Horde
// boss-deck cards, tdag, #6479):
//
//	"Whenever a Reveler attacks, Dance of Flame deals 1 damage to each player."
//
// One trigger per attacking Reveler, whoever controls it (CR 603.2c). The damage
// is one simultaneous event to every player still in the game.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "898498e6-ff56-4b00-ab8c-f13a76a0daee",
		Name:         "Dance of Flame",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.IsCreature() && c.HasSubtype(source.TextSubtype("Reveler"))
			}, "Dance of Flame — 1 damage to each player", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return g.DamageInstanceForEffect(func() error {
					for _, p := range g.Seats {
						if p == nil || p.Eliminated {
							continue
						}
						if err := (effects.DealDamage{Source: ctx.Source(), Target: p.ID, Amount: 1}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				})
			}),
		},
	})
}
