package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spirit of the Season — Creature — Treefolk Spirit {1}{G}{G}, 3/3 (Unsanctioned, S82 gap7 batch f265,
// #6479):
//
//	"When this creature enters, it gains haste if it's summer. Put a +1/+1 counter on it if it's
//	 autumn. You gain 5 life if it's winter. If it's spring, search your library for a basic land
//	 card, reveal it, put it into your hand, then shuffle."
//
// The season is the real one, read off the server's clock when the trigger resolves (Q11 (a), the
// calendar of game/calendar_clock.go: UTC, meteorological, northern hemisphere), so exactly one of
// the four sentences applies. The haste has no duration, so it lasts as long as the creature stays on
// the battlefield (CR 611.2a, CR 400.7); the counter and the haste do nothing for a creature that has
// left. The search is not optional, so the library is shuffled, and a basic land may still be missed
// (CR 701.23b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "408daaa3-29c6-4a98-8e7c-19b97ecf606c",
		Name:         "Spirit of the Season",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Spirit of the Season — by the season: summer, it gains haste; autumn, a +1/+1 counter; winter, you gain 5 life; spring, search for a basic land card",
				spiritOfTheSeasonEnters),
		},
	})
}

func spiritOfTheSeasonEnters(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	switch game.CalendarSeason(g.CalendarNowForEffect()) {
	case "summer":
		if effects.SourceIsStillThisPermanent(g, item) {
			return effects.ScopedEffectFor{
				Target:   item.SourceCardID,
				Mods:     []game.Mod{game.AddKeywordsMod("haste")},
				Duration: g.PinnedTo(game.IndefiniteDuration(), item.SourceCardID),
				Label:    "Spirit of the Season — haste",
			}.Apply(ctx)
		}
	case "autumn":
		return effects.PlusOneCounterOnThisIfStillHere(ctx)
	case "winter":
		return effects.GainLife{Amount: 5}.Apply(ctx)
	default: // spring
		return effects.SearchLibrary{
			Player:    item.Controller,
			Predicate: effects.IsBasicLand,
			Dest:      game.ZoneHand,
			Limit:     1,
			Reveal:    true,
			Shuffle:   true,
			Reason:    "Spirit of the Season — search for a basic land card",
		}.Apply(ctx)
	}
	return nil
}
