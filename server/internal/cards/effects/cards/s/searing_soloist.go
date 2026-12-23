package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Searing Soloist — Creature — Orc Bard {2}{R}{R}, 3/3 (Alchemy):
//
//	"When this creature enters, conjure a card named Aria of Flame onto
//	 the battlefield.
//	 If a red source you control would deal damage to a permanent or
//	 player, it deals that much damage plus 1 instead."
//
// Torbran's replacement (CR 614.1, CR 616) with +1, and with every
// permanent or player as a recipient, not only an opponent's. The source's
// colour is read off the damage event's snapshot, so a creature that has
// left is still the red source it last was. The conjured Aria of Flame is
// a real card (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6292a42e-c4a3-4670-afcf-20df1c7767e4",
		Name:         "Searing Soloist",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Searing Soloist — conjure a card named Aria of Flame onto the battlefield",
				effects.Do(effects.CheckConjure("Searing Soloist",
					effects.Conjure{Names: []string{"Aria of Flame"}, Zone: game.ZoneBattlefield}))),
		},
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				return ev.Kind == game.RepEventDamage && ev.DamageAmount > 0 && ev.DamageSource != uuid.Nil &&
					ev.DamageTarget != uuid.Nil &&
					effects.DamageSourceIsRedControlledBy(ev, g, src.Controller, false)
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.DamageAmount++
				return nil
			},
			Modification: game.ModifyAdd(1),
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Searing Soloist: +1 damage",
		}},
	})
}
