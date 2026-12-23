package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Angrath's Marauders — 4/4 Creature — Human Pirate for {5}{R}{R}:
//
//	"If a source you control would deal damage to a permanent or
//	player, it deals double that damage to that permanent or player
//	instead."
//
// The first damage-modifying replacement in the catalog — S17 built
// the pipeline and Fog only ever cancelled events; this one rewrites
// the amount. Everything routed through the damage pipeline doubles:
// combat damage, Reckless Fireweaver pings, a cracked Bombardment.
//
// CR 615.9 / 616: with a second doubler (Solphim) the affected
// player orders them, and doubling twice is x4 either way, so the
// order prompt is invisible here — unlike the Doubling Season /
// Hardened Scales pair, where order changes the result.
func init() {
	Register(Spec{
		OracleID:     "2d4976d4-649c-4d42-ac5a-ada4b46a480c",
		Name:         "Angrath's Marauders",
		Completeness: CompletenessFull,
		// #6638: what it adds, so the bot prices the sources it adds to.
		Purpose: game.Purpose{DamageBonus: &game.DamageBonus{Times: 2}},
		Replacements: []game.ReplacementEffect{{
			Watches:  []game.EventKind{game.EventDealDamage},
			RowLabel: "Damage your sources would deal is doubled.",
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 {
					return false
				}
				return DamageSourceControlledBy(ev, g, src.Controller)
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.DamageAmount *= 2
				return nil
			},
			Modification: game.ModifyMultiply(2),
			Label:        "Angrath's Marauders: double that damage",
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
		}},
	})
}

// damageSourceControlledBy reports whether the damage event's source
// is a permanent (or spell) controlled by the given player, read
// through damageSourceCharacteristics (#1430) — the event's
// last-known controller (CR 608.2h) for a source that has already
// left the battlefield, not whoever the card in its new zone belongs
// to now. A stolen creature's "when this dies" damage is still
// attributed to the player who controlled it when it died, even
// though the graveyard card goes home to its owner.
func DamageSourceControlledBy(ev *game.ReplacementEvent, g *game.Game, controller uuid.UUID) bool {
	ch, ok := DamageSourceCharacteristics(ev, g)
	return ok && ch.Controller == controller
}
