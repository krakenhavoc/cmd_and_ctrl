package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wild Pair — Enchantment {4}{G}{G} (Conspiracy: Take the Crown, S82 gap batch
// c010, #5540):
//
//	"Whenever a creature enters, if you cast it from your hand, you may search
//	 your library for a creature card with the same total power and toughness,
//	 put it onto the battlefield, then shuffle."
//
// One trigger per creature of any controller that you cast from your hand
// (the cast's provenance, CR 400.7d: a creature that was not cast, or was cast
// by someone else or from another zone, does not count; the condition is a
// fact that cannot change before the trigger resolves, so CR 603.4's recheck
// is the same answer). "Total power and toughness" is the entering creature's
// as it is as the trigger resolves, or as it last existed if it has left (CR
// 608.2h); the library cards are read at their printed values, a `*` by
// its own ability (CR 208.2a). Searching is
// optional, and the library is shuffled when it is.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4fdde84f-4103-4209-a296-60d1bf94af65",
		Name:         "Wild Pair",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.IsCreature() && c.Provenance.Caster == source.Controller && c.Provenance.FromZone == game.ZoneHand
			}, "Wild Pair — search for a creature card with the same total power and toughness and put it onto the battlefield",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					info, ok := ctx.TriggeringPermanent()
					if !ok {
						return nil
					}
					total := info.Power + info.Toughness
					return effects.SearchLibrary{
						Player: item.Controller,
						Predicate: func(c game.Card) bool {
							return c.IsCreature() && g.PowerAnywhereForEffect(c)+g.ToughnessAnywhereForEffect(c) == total
						},
						Dest:    game.ZoneBattlefield,
						Limit:   1,
						Shuffle: true,
						Reason:  "Wild Pair — a creature card with total power and toughness " + effects.ItoaC010(total),
						Source:  item.SourceCardID,
					}.Apply(ctx)
				}), "Wild Pair — search your library for a creature card with the same total power and toughness?"),
		},
	})
}
