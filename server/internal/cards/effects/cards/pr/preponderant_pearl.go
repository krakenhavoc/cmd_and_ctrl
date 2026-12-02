package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Preponderant Pearl — Kindred Artifact — Merfolk {U} (Year of Lorwyn Eclipsed,
// Arena Alchemy; #6479):
//
//	"When this artifact enters, conjure a card named Ponder into your hand.
//	 Whenever one or more Merfolk you control deal combat damage to a player,
//	 sacrifice this artifact. If you do, conjure a card named Flooded Strand into
//	 your hand."
//
// The damage trigger is the shared "one or more creatures you control deal
// combat damage to a player" (one trigger per damage step, CR 510.2), and the
// Flooded Strand follows only a sacrifice that really happened (IfItWentTail).
//
// No simplification.
func init() {
	isMerfolk := func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.HasSubtypeWord("Merfolk") }
	effects.Register(effects.Spec{
		OracleID:     "a02ac6f9-7551-4f4b-b73e-fc5e9ffd90b0",
		Name:         "Preponderant Pearl",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Preponderant Pearl — conjure a card named Ponder into your hand",
				effects.Do(effects.CheckConjure("Preponderant Pearl", effects.Conjure{Names: []string{"Ponder"}, Zone: game.ZoneHand}))),
			effects.WheneverOneOrMoreCreaturesYouControlDealCombatDamageToAPlayer(isMerfolk,
				"Preponderant Pearl — sacrifice it; if you do, conjure a card named Flooded Strand into your hand",
				effects.SacrificeThisThen("then/preponderant-pearl-flooded-strand", func(ctx *effects.Context) error {
					return effects.CheckConjure("Preponderant Pearl", effects.Conjure{Names: []string{"Flooded Strand"}, Zone: game.ZoneHand}).Apply(ctx)
				})),
		},
	})
}
