package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Malcolm, Keen-Eyed Navigator — 2/2 Legendary Creature — Siren
// Pirate for {2}{U}:
//
//	"Flying
//	 Whenever one or more Pirates you control deal damage to your
//	 opponents, you create a Treasure token for each opponent dealt
//	 damage.
//	 Partner"
//
// Breeches, Brazen Plunderer's trigger paying out in mana instead of
// cards — the ramp half of the same attack. Both partners in the
// same deck is the intended line.
//
// No "combat" in the printed text, so a Pirate's noncombat damage counts too.
// The whole batch of damage is one trigger, and its one creation makes a
// Treasure for each opponent hit (effects.OneOrMoreDamagedYourOpponents): three
// Pirates into three opponents make three, and "create one additional
// Treasure" (Xorn) adds one, not three.
//
// Partner is a deck-construction rule (CR 702.124h) that internal/deck
// reads off the oracle text (#2874), so Malcolm can be one of two
// partner commanders.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a66f8b44-0163-4456-b152-4acefab896a4",
		Name:            "Malcolm, Keen-Eyed Navigator",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.OneOrMoreDamagedYourOpponents("Malcolm — create a Treasure", effects.Cmdr2B05PirateDealtDamageToAPlayer,
				func(ctx *effects.Context, opponents []uuid.UUID) error {
					return effects.CreateToken{Template: effects.TreasureToken(), N: len(opponents)}.Apply(ctx)
				}),
		},
	})
}
