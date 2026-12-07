package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Secret Lair — Plane — Unknown (Unknown Event, S82 GAP8 g076, S8-39,
// #6479):
//
//	"When you planeswalk here, each player searches their library for a
//	 shiny card, reveals it, puts it into their hand, then shuffles.
//	 (Foil cards and Secret Lair cards are shiny.)
//	 Shiny cards have protection from non-shiny cards.
//	 Whenever chaos ensues, reveal cards from the top of your library
//	 until you reveal a shiny nonland card. You may cast it without paying
//	 its mana cost. If you don't, put it into your hand. Put the other
//	 revealed cards on the bottom of your library in a random order."
//
// "Shiny" (owner answer Q21 c): a copy its deck entry marked foil
// (PrintedFacts.Foil) or a Secret Lair printing (S7-10), effects.IsShiny.
// A token or a copy has no printing, so it is never shiny.
//
// The planeswalk trigger is one search per player still in the game, each
// over their own library (Avatar of Growth's shape); a search for a
// quality may find nothing (CR 701.23b), and each still shuffles.
//
// The static is two: shiny permanents and shiny spells (the stack step,
// AffectsSpells) have "protection from non-shiny cards"
// (game.ProtectionFromNonShinyCards): a source that is a card and is not
// shiny is stopped (CR 702.16b-e); a token, a copy and their abilities are
// not cards and are not stopped. It works while the plane is face up (CR
// 901.7).
//
// The chaos ability reveals until a shiny nonland card; the other revealed
// cards go to the bottom in a random order, which leaves the hit on top,
// and the hit is offered as a free cast from the library during the
// resolution (CR 608.2g) or put into the hand. With no such card, every
// revealed card goes to the bottom.
//
// No simplification.
func init() {
	const name = "Secret Lair"
	effects.Register(effects.Spec{
		OracleID:     "14fb855f-d1d6-4af3-a8f8-1e7dcb2cc9e5",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.B16GrantKeywords(func(target *game.Card, _ *game.Game, _ *game.Card) bool {
				return effects.IsShiny(target)
			}, game.ProtectionFromNonShinyCards),
			effects.AllSpellsHave(effects.ShinyCard(), game.ProtectionFromNonShinyCards),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThis(name+" — each player searches for a shiny card", secretLairSearch),
			effects.WheneverChaosEnsues(name+" — reveal until a shiny nonland card, cast it free or put it into your hand", secretLairChaos),
		},
	})
}

func secretLairSearch(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		if err := (effects.SearchLibrary{
			Player:    p.ID,
			Predicate: func(c game.Card) bool { return effects.IsShiny(&c) },
			Dest:      game.ZoneHand,
			Limit:     1,
			Reveal:    true,
			Shuffle:   true,
			Reason:    "Secret Lair — search for a shiny card",
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

func secretLairChaos(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	you := item.Controller
	run, hit := effects.RevealUntil(ctx, you, func(c game.Card) bool {
		return !c.IsLand() && effects.IsShiny(&c)
	}, "Secret Lair — reveal until a shiny nonland card")
	var others []uuid.UUID
	for _, id := range run {
		if id != hit {
			others = append(others, id)
		}
	}
	if len(others) > 0 {
		if err := g.PutOnBottomInRandomOrderForEffect(you, game.ZoneLibrary, others); err != nil {
			return err
		}
	}
	if hit == uuid.Nil {
		return nil
	}
	return g.OfferFreePlayFromTopOrHandForEffect(game.FreePlayFromTop{
		Player:       you,
		Source:       item.SourceCardID,
		SourceName:   "Secret Lair",
		MaxManaValue: 1 << 30,
		Reveal:       true,
	})
}
