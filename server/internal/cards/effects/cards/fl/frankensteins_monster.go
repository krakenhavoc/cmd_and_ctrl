package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Frankenstein's Monster — Creature — Zombie {X}{B}{B}, 0/1 (The Dark,
// S82 seam entry-exile-x-from-graveyard, #5638):
//
//	"As this creature enters, exile X creature cards from your graveyard.
//	 If you can't, put this creature into its owner's graveyard instead of
//	 onto the battlefield. For each creature card exiled this way, this
//	 creature enters with a +2/+0, +1/+1, or +0/+2 counter on it."
//
// AsEntersExileXFromYourGraveyard (ADR 0170 amendment 2026-12-01): an
// entry replacement (CR 614.1c) whose choice is made before the creature
// is on the battlefield (CR 614.12). X is the spell's X (CR 107.3m); with
// fewer than X creature cards in its controller's graveyard it goes to
// its owner's graveyard instead and never enters. Each creature card that
// really reached exile buys one counter, the kind chosen card by card
// (CR 122.1a). Put onto the battlefield other than by resolving, X is 0
// (CR 107.3g): it exiles nothing and enters as a 0/1.
//
// No simplification.
func init() {
	const name = "Frankenstein's Monster"
	effects.Register(effects.Spec{
		OracleID:     "100218ce-1572-4bce-bb00-d2df5f68705c",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.AsEntersExileXFromYourGraveyard(name, "creature cards",
				func(c game.Card) bool { return c.IsCreature() },
				"+2/+0", game.CounterPlusOne, "+0/+2"),
		},
	})
}
