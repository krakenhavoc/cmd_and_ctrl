package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Legend of Arena — Legendary Enchantment — Saga {1}{U}{R}{W} (Mystery
// Booster playtest 2018, S82 GAP7 batch f237, seam S7-22, #6479):
//
//	"The Legend of Arena can be your commander.
//	 I, II — Create a 2/1 red Human Wizard creature token. Spells you cast
//	 this turn cost {1} less to cast for each Wizard you control.
//	 III — Search your library for a planeswalker card, put it onto the
//	 battlefield, then shuffle your library. It enters with an additional
//	 loyalty counter on it for each Wizard you control."
//
// "Can be your commander" is a deck-construction rule (CR 903.3a) the deck
// checker already reads. As a commander the Saga is cast from the command
// zone like any commander, and after its last chapter it is sacrificed and
// may return to the command zone (CR 903.9a).
//
// I and II are two chapters of one printed line, registered once per
// chapter (CR 714.2b). The cost reduction is a this-turn promise on every
// spell the controller casts (Academy Loremaster's shape) that counts
// Wizards the controller controls as each spell is priced (CR 601.2f), so a
// Wizard made or lost later in the turn changes it. III counts Wizards as
// it resolves and has the found planeswalker enter with that many more
// loyalty counters; the search may find nothing (CR 701.23b).
//
// No simplification.
func init() {
	const name = "The Legend of Arena"
	wizards := func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		if err := (effects.CreateToken{Template: effects.TokenCard("2/1 red Human Wizard"), N: 1}).Apply(ctx); err != nil {
			return err
		}
		return effects.GrantNextSpellPromise{From: name, Promise: game.NextSpellPromise{
			AffinityFor:        ctx.TextSubtype("Wizard"),
			EveryMatchingSpell: true,
			Text:               "Spells you cast this turn cost {1} less to cast for each Wizard you control.",
		}}.Apply(ctx)
	}
	chapterOneTwo := "create a 2/1 red Human Wizard creature token; spells you cast this turn cost {1} less to cast for each Wizard you control"
	effects.Register(effects.Spec{
		OracleID:     "51dddde5-c826-4adc-8fca-0a7f9b6cf17f",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.ChapterTrigger(1, effects.SagaChapterLabel(name, 1, chapterOneTwo), wizards),
			effects.ChapterTrigger(2, effects.SagaChapterLabel(name, 2, chapterOneTwo), wizards),
			effects.ChapterTrigger(3, effects.SagaChapterLabel(name, 3, "search your library for a planeswalker card and put it onto the battlefield with an additional loyalty counter for each Wizard you control, then shuffle"),
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					n := effects.WizardsYouControl(ctx)
					var counters map[string]int
					if n > 0 {
						counters = map[string]int{game.CounterLoyalty: n}
					}
					return effects.SearchLibrary{
						Player:             item.Controller,
						Predicate:          func(c game.Card) bool { return c.IsPlaneswalker() },
						Dest:               game.ZoneBattlefield,
						Limit:              1,
						Shuffle:            true,
						EntersWithCounters: counters,
						Reason:             name + " — search your library for a planeswalker card",
					}.Apply(ctx)
				}),
		},
	})
}
