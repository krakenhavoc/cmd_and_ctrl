package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Momir Vig, Simic Visionary — Legendary Creature — Elf Wizard {3}{G}{U}, 2/2
// (Dissension, S82 OLD gap d072, #5598):
//
//	"Whenever you cast a green creature spell, you may search your library for a
//	 creature card, reveal it, then shuffle and put that card on top.
//	 Whenever you cast a blue creature spell, reveal the top card of your
//	 library. If it's a creature card, put that card into your hand."
//
// Two cast triggers, each over the spell as cast (a green-and-blue creature
// spell triggers both; they go on the stack together). The first is
// Mwonvuli Beast Tracker's search to the top with Optional's "may". The second
// reveals the top card and takes it only if it is a creature card (Ad Nauseam's
// reveal, then the bounce primitive that moves a library card to hand).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6202d1cf-5359-4783-846d-7f35460e42b4",
		Name:         "Momir Vig, Simic Visionary",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.WheneverYouCast(effects.And(effects.Creature(), effects.OfColor("G")),
				"Momir Vig — you may search your library for a creature card, reveal it, then shuffle and put that card on top",
				func(g *game.Game, item *game.StackItem) error {
					return effects.SearchLibrary{
						Player:    item.Controller,
						Predicate: effects.IsCreatureCard,
						Dest:      game.ZoneLibrary,
						ToTop:     true,
						Limit:     1,
						Reveal:    true,
						Shuffle:   true,
						Reason:    "Momir Vig — search your library for a creature card",
					}.Apply(effects.NewContext(g, item))
				}), "Search your library for a creature card and put it on top?"),
			effects.WheneverYouCast(effects.And(effects.Creature(), effects.OfColor("U")),
				"Momir Vig — reveal the top card of your library; if it's a creature card, put it into your hand",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var revealed []uuid.UUID
					if err := (effects.RevealTopOfLibrary{N: 1, Reason: "Momir Vig — reveal the top card of your library", Revealed: &revealed}).Apply(ctx); err != nil {
						return err
					}
					if len(revealed) == 0 {
						return nil
					}
					if c, ok := g.LookupCardForEffect(revealed[0]); !ok || !c.IsCreature() {
						return nil
					}
					return effects.BounceToHand{Target: revealed[0]}.Apply(ctx)
				}),
		},
	})
}
