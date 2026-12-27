package cardsx

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Yisan, the Wanderer Bard — Legendary Creature — Human Rogue Bard {2}{G},
// 2/3 (Commander Masters):
//
//	"{2}{G}, {T}, Put a verse counter on Yisan: Search your library for a
//	 creature card with mana value equal to the number of verse counters on
//	 Yisan, put it onto the battlefield, then shuffle."
//
// The counter is a cost (Mazemind Tome's), so the number a search looks for
// is the count after the payment; it is read as the ability resolves, from
// Yisan if she is still there and as she last existed if she is not
// (CR 608.2h, Context.SourcePermanent). A search that finds nothing at that
// mana value still shuffles. The ability is not sorcery speed and the {T}
// needs Yisan to have been under her controller's control since the turn
// began.
//
// No simplification.
func init() {
	const verse = "verse"
	effects.Register(effects.Spec{
		OracleID:     "7f4b0233-a2b0-41a2-8448-2df1f845148c",
		Name:         "Yisan, the Wanderer Bard",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{G}, {T}, Put a verse counter on Yisan: Search your library for a creature card with mana value equal to the number of verse counters on Yisan, put it onto the battlefield, then shuffle.",
			Purpose: game.Purpose{Answers: game.AnswerMakesBlocker, Tutors: 1},
			Cost:    effects.Plus(effects.ManaCost("{2}{G}"), effects.TapCost(), effects.AddCounterToThis(verse, 1)),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				info, ok := ctx.SourcePermanent()
				if !ok {
					return nil
				}
				want := info.Counters[verse]
				return effects.SearchLibrary{
					Player: item.Controller,
					Predicate: func(c game.Card) bool {
						return c.IsCreature() && c.ManaValue() == want
					},
					Dest:    game.ZoneBattlefield,
					Limit:   1,
					Shuffle: true,
					Reason:  "Yisan, the Wanderer Bard — a creature card with mana value " + strconv.Itoa(want),
				}.Apply(ctx)
			},
		}},
	})
}
