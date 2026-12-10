package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Follow the Tracks — Sorcery {2}{G} (Alchemy Horizons: Baldur's Gate,
// Arena; S82 gap7 batch f207, #6479):
//
//	"Conjure a card of your choice from Follow the Tracks's spellbook onto
//	 the battlefield."
//
// The whole list is offered (the five Gates) and the pick is conjured onto
// the battlefield: ConjureFromSpellbookOfYourChoice, the S7-18 seam
// (spellbooks.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f1c260ea-5b9a-4925-b352-312762fba32f",
		Name:         "Follow the Tracks",
		Completeness: effects.CompletenessFull,
		OnResolve: effects.ResolveSteps(effects.ConjureFromSpellbookOfYourChoice{
			Book: effects.CheckSpellbook("Follow the Tracks"), Zone: game.ZoneBattlefield,
		}),
	})
}
