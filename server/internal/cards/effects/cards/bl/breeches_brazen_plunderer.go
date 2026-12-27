package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Breeches, Brazen Plunderer — 3/3 Legendary Creature — Goblin
// Pirate for {3}{R}:
//
//	"Menace
//	 Whenever one or more Pirates you control deal damage to your
//	 opponents, exile the top card of each of those opponents'
//	 libraries. You may play those cards this turn, and you may
//	 spend mana as though it were mana of any color to cast those
//	 spells.
//	 Partner"
//
// Ragavan's effect widened to the whole team, and with the two
// clauses that Ragavan lacks: "play" rather than "cast", so a land
// off the top is castable — sorry, playable — and the mana
// relaxation that makes an off-colour steal actually usable in a
// two-colour deck.
//
// No "combat" in the printed text, so a Pirate's noncombat damage counts too.
// The whole batch of damage is one trigger, and its one resolution exiles the
// top card of each opponent hit (effects.OneOrMoreDamagedYourOpponents).
//
// Partner is a deck-construction rule (CR 702.124h) that internal/deck
// reads off the oracle text (#2874), so Breeches can be one of two
// partner commanders.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "eb77f7dc-e9e4-44ef-8616-9f4e737e8ca5",
		Name:            "Breeches, Brazen Plunderer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Triggered: []game.TriggeredAbility{
			effects.OneOrMoreDamagedYourOpponents("Breeches — exile their top card, playable this turn", effects.Cmdr2B05PirateDealtDamageToAPlayer,
				func(ctx *effects.Context, opponents []uuid.UUID) error {
					for _, opp := range opponents {
						if err := (effects.ExileTopWithPermission{From: opp, GrantTo: ctx.Controller(), N: 1, AnyColor: true}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
