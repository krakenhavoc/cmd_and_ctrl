package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Trail of the Mage-Rings — Plane — Vryn (Planechase Anthology):
//
//	"Instant and sorcery spells have rebound. (The spell's controller
//	 exiles the spell as it resolves if they cast it from their hand. At
//	 the beginning of that player's next upkeep, they may cast that card
//	 from exile without paying its mana cost.)
//	 Whenever chaos ensues, you may search your library for an instant or
//	 sorcery card, reveal it, put it into your hand, then shuffle."
//
// The first ability is a static over the spells on the stack, for every
// player's (CR 901.13), and the rebound itself is the engine's, read with
// HasKeyword as a printed rebound is. The search is "you may": a tutor, so
// it declares its purpose (ADR 0126).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b2c95c7a-a04c-46ef-a879-6eb08e444093",
		Name:         "Trail of the Mage-Rings",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.AllSpellsHave(effects.Or(effects.Instant(), effects.Sorcery()), game.KeywordRebound)},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.WheneverChaosEnsues("Trail of the Mage-Rings — you may search your library for an instant or sorcery card, reveal it, and put it into your hand",
				func(g *game.Game, item *game.StackItem) error {
					return effects.SearchLibrary{
						Player:    item.Controller,
						Predicate: effects.B08IsInstantOrSorceryCard,
						Dest:      game.ZoneHand,
						Limit:     1,
						Reveal:    true,
						Shuffle:   true,
						Optional:  true,
						Reason:    "Trail of the Mage-Rings — an instant or sorcery card, revealed, to your hand",
					}.Apply(effects.NewContext(g, item))
				}), game.Purpose{Tutors: 1}),
		},
	})
}
