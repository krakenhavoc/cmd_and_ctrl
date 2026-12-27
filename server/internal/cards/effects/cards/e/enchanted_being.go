package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Enchanted Being — Creature — Human {1}{W}{W}, 2/2 (Legends, S82 OLD batch 878,
// #5639):
//
//	"Prevent all combat damage that would be dealt to this creature by enchanted
//	 creatures."
//
// Istvan's standing CR 615 prevention narrowed to combat damage (CR 510.2) whose
// source is a creature with an Aura attached to it, judged as the damage would be
// dealt. An Equipment does not enchant.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c98b725e-ca16-4576-bf53-653d4028d861",
		Name:         "Enchanted Being",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches:         []game.EventKind{game.EventDealDamage},
			Prevention:      true,                     // CR 615.1a
			PreventionNames: game.PreventionNamesBoth, // CR 801.13b
			PreventsAll:     true,
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if ev.Kind != game.RepEventDamage || !ev.IsCombatDamage || ev.DamageTarget != src.InstanceID {
					return false
				}
				dealer, ok := g.LookupCardForEffect(ev.DamageSource)
				if !ok || !dealer.IsCreature() {
					return false
				}
				for _, a := range g.BattlefieldCardsForEffect() {
					if a.IsAttachedTo(dealer.InstanceID) && a.IsAura() {
						return true
					}
				}
				return false
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.Cancel()
				return nil
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Enchanted Being — prevent all combat damage that would be dealt to it by enchanted creatures",
		}},
	})
}
