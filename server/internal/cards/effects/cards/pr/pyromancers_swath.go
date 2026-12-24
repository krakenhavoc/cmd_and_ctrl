package cardspr

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pyromancer's Swath — Enchantment {2}{R} (Future Sight, #5594):
//
//	"If an instant or sorcery source you control would deal damage to a
//	 permanent or player, it deals that much damage plus 2 to that permanent or
//	 player instead.
//	 At the beginning of each end step, discard your hand."
//
// Pyromancer's Gauntlet's damage replacement (CR 614, CR 616.1) without its
// colour clause: the source is read as it deals the damage (CR 608.2h), must
// be controlled by the Swath's controller and be an instant or a sorcery; a
// creature's damage and damage of 0 are not boosted. The discard is Grafted
// Skullcap's whole-hand discard at EVERY player's end step (not only yours),
// made by the Swath's controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9931a999-ee1b-465b-a912-9f4697a01014",
		Name:         "Pyromancer's Swath",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 || ev.DamageTarget == uuid.Nil || src == nil {
					return false
				}
				ch, ok := effects.DamageSourceCharacteristics(ev, g)
				if !ok || ch.Controller != src.Controller {
					return false
				}
				return slices.ContainsFunc(ch.Types, func(t string) bool {
					return effects.HasFold([]string{t}, "Instant") || effects.HasFold([]string{t}, "Sorcery")
				})
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.DamageAmount += 2
				return nil
			},
			Modification: game.ModifyAdd(2),
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Pyromancer's Swath: +2 damage from an instant or sorcery source you control",
		}},
		Triggered: []game.TriggeredAbility{
			effects.AtEachStep(game.StepEnd, "Pyromancer's Swath — discard your hand", effects.S82OldB722DiscardYourHand),
		},
	})
}
