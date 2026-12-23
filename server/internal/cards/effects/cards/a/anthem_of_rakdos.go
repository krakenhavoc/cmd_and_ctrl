package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Anthem of Rakdos — Enchantment {2}{B}{R}{R} (Dissension, S82 OLD gap d070,
// #5598):
//
//	"Whenever a creature you control attacks, it gets +2/+0 until end of turn
//	 and this enchantment deals 1 damage to you.
//	 Hellbent — As long as you have no cards in hand, if a source you control
//	 would deal damage to a permanent or player, it deals double that damage to
//	 that permanent or player instead."
//
// The trigger fires once per attacking creature you control (Fervent Charge's
// shape), pumps that creature and deals 1 damage to you. The hellbent clause
// is a damage replacement (CR 614.1, Furnace of Rath's shape) that applies only
// to sources its controller controls (read from the source's last-known
// characteristics) and only while its controller's hand is empty; it also
// doubles the Anthem's own 1 damage to you.
//
// No simplification.
func init() {
	const label = "Anthem of Rakdos — it gets +2/+0 until end of turn and this enchantment deals 1 damage to you"
	effects.Register(effects.Spec{
		OracleID:     "aba0f637-2d8d-43df-9002-08541ab42944",
		Name:         "Anthem of Rakdos",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.AttackDeclaredByYou(ev, source.Controller)
			}, label, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if err := (effects.BoostUntilEOT{
					Target: item.Trigger.Event.CardID,
					Power:  2,
					Label:  "Anthem of Rakdos — +2/+0",
				}).Apply(ctx); err != nil {
					return err
				}
				return effects.DealDamage{Source: item.SourceCardID, Target: item.Controller, Amount: 1}.Apply(ctx)
			}),
		},
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 || ev.DamageTarget == uuid.Nil || src == nil {
					return false
				}
				if !effects.R35YouHaveNoCardsInHand(g, src.Controller, uuid.Nil) {
					return false
				}
				ch, ok := effects.DamageSourceCharacteristics(ev, g)
				return ok && ch.Controller == src.Controller
			},
			Commutes: game.CommuteDamageMultiply,
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.DamageAmount *= 2
				return nil
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Anthem of Rakdos — Hellbent: damage from a source you control is doubled",
		}},
	})
}
