package cardsri

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ring Out — Instant {1}{U} (Unknown Event, S82 GAP10 seam S10-16, #6479):
//
//	"Counter target noncreature spell.
//	 Whenever an opponent casts a spell named Sol Ring, if Ring Out is in
//	 your library, you may search you library for Ring Out, and cast it
//	 without paying its mana cost targeting that Sol Ring, then shuffle."
//
// The trigger watches from the library (TriggeredAbility.Zones, #925): its
// source is the Ring Out in its owner's library, and "an opponent" is an
// opponent of that owner (CR 108.4). "If Ring Out is in your library" is an
// intervening if (CR 603.4), checked as the opponent casts and again as the
// trigger resolves: a card named Ring Out in the owner's library.
//
// "You may search" is the search prompt's own decline (Optional). A found
// Ring Out stays where it is while it is cast (HoldFound), and it is offered
// through the resolution cast (CR 608.2g) under a free permission that fixes
// its target to that Sol Ring spell (CastPermission.FixedTargets, S10-16):
// the cast announces that target and no other. "Cast it" is the instruction
// once the search is made (Must): the decline is refused while the cast is
// legal, and is the only answer when Sol Ring has left the stack or can't be
// targeted. Then the library is shuffled, whether or not it was cast.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     RingOutOracleID,
		Name:         "Ring Out",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetSpell("target noncreature spell", effects.Noncreature()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 {
				return nil
			}
			return effects.CounterTarget{StackID: item.Targets[0].ID}.Apply(ctx)
		},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventCast},
			Zones:   []game.ZoneKind{game.ZoneLibrary},
			AppliesTo: func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
				return effects.AnOpponentCast(func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
					return game.CardNameMatches(c, "Sol Ring")
				})(ev, source, lki, g) && ringOutInLibrary(g, source.Owner)
			},
			Key: "Ring Out — search for Ring Out and cast it targeting that Sol Ring",
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				owner := ctx.Controller()
				if !ringOutInLibrary(g, owner) || item.Trigger == nil {
					return nil
				}
				return g.SearchLibraryThenForEffect(game.SearchLibrarySpec{
					Player:    owner,
					Source:    ctx.Source(),
					Pred:      func(c game.Card) bool { return game.CardNameMatches(c, "Ring Out") },
					Dest:      game.ZoneLibrary,
					HoldFound: true,
					Limit:     1,
					Optional:  true,
					Reason:    "Ring Out — search your library for Ring Out",
					ThenTail:  ctx.ItemTail(ringOutFound),
				})
			},
		}},
	})
}

// RingOutOracleID is the card's oracle_id.
const RingOutOracleID = "b23dc03a-6493-4f9f-b96a-60eeb12902f7"

// ringOutInLibrary reports whether a card named Ring Out is in `player`'s
// library.
func ringOutInLibrary(g *game.Game, player uuid.UUID) bool {
	p := g.PlayerByIDForEffect(player)
	if p == nil || p.Library == nil {
		return false
	}
	for _, c := range p.Library.Cards {
		if game.CardNameMatches(c, "Ring Out") {
			return true
		}
	}
	return false
}

// ringOutFound is the rest of the trigger once the search is made: the
// free cast of the found Ring Out targeting that Sol Ring, then the
// shuffle. An on-disk key.
var ringOutFound = effects.CardTail("ring-out/found", func(ctx *effects.Context, o game.TailOutcome) error {
	g, owner := ctx.Game, ctx.Controller()
	if len(o.IDs) == 0 || ctx.Item == nil || ctx.Item.Trigger == nil {
		return g.ShuffleLibraryForEffect(owner)
	}
	perm := g.FreeCastFromLibraryPermission(owner, ctx.Source(), "Ring Out")
	perm.FixedTargets = []uuid.UUID{ctx.Item.Trigger.Event.CardID}
	perm.Label = "Ring Out — cast it without paying its mana cost targeting that Sol Ring"
	if g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      owner,
		Source:       ctx.Source(),
		Reason:       "Ring Out",
		Cards:        o.IDs[:1],
		Permission:   &perm,
		Keyword:      game.MayCastKeywordFreeCast,
		AcceptLabel:  "Cast it targeting that Sol Ring",
		DeclineLabel: "Shuffle",
		Then:         effects.ThenChooserShuffles,
		Must:         true,
	}) {
		return nil
	}
	return g.ShuffleLibraryForEffect(owner)
})
