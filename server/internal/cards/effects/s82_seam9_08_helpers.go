package effects

import (
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam9_08_helpers.go — S82 seam S9-08 (#6479, GAP9 plan): Scavenger
// Hunt, the Unfinity Attraction printed in six variants, three of which
// are built (the other three name items Tagger has no exact tag for, Q15
// (b)).
//
//	"Visit — Choose <item>, <item>, or <item> at random. You have ten
//	 seconds to search your library and reveal a card with the chosen
//	 item in its art. If you do, claim the prize! Then shuffle.
//	 Prize — You get {TK}{TK}, then you may put a sticker on a nonland
//	 permanent you own. Sacrifice Scavenger Hunt and open an Attraction."

// ScavengerItem is one item a Scavenger Hunt names, as Scryfall Tagger
// slugs (owner answer Q15 (b)): an artwork shows the item when it is
// tagged with every slug of at least one of AnyOf ("a book or scroll" is
// {{book}, {scroll}}; "horns and tusks" is {{horns, tusks}}).
type ScavengerItem struct {
	// Label is the item as printed ("a book or scroll"), the word the
	// random choice announces.
	Label string
	AnyOf [][]string
}

// shows reports whether c's printed artwork is known to show the item. A
// card's art is read from the Tagger lists alone: an artwork not in a
// slug's list does not show it.
func (it ScavengerItem) shows(c game.Card) bool {
	for _, all := range it.AnyOf {
		ok := len(all) > 0
		for _, tag := range all {
			if shows, known := c.PrintedArtShows(tag); !known || !shows {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

// ScavengerHuntTimeLimit is "you have ten seconds".
const ScavengerHuntTimeLimit = 10 * time.Second

// ScavengerHuntVisit is a Scavenger Hunt's visit: one of items is chosen
// at random (the keyed pick stream, announced as the Attraction's chosen
// option while it is on the battlefield), then a ten-second search of the
// library on the table clock (S9-09's timed prompt) for a card whose art
// shows it, revealed and left in the library. A card found claims the
// prize; the library is shuffled either way.
func ScavengerHuntVisit(name string, items []ScavengerItem) game.TriggeredAbility {
	labels := make([]string, len(items))
	for i, it := range items {
		labels[i] = it.Label
	}
	return Visit(name, func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		you, src := ctx.Controller(), ctx.Source()
		var chosen string
		if OnBattlefield(g, src) {
			chosen = g.ChooseRandomOptionForEffect(you, src, labels)
		}
		if chosen == "" {
			// The Attraction has left the battlefield: the choice is still
			// made, from the same stream, with nothing to keep it on.
			if i := g.ChooseIndexAtRandomForEffect(RandomDraw(ctx), len(labels)); i >= 0 {
				chosen = labels[i]
			}
		}
		var it ScavengerItem
		for _, x := range items {
			if x.Label == chosen {
				it = x
			}
		}
		return g.SearchLibraryThenForEffect(game.SearchLibrarySpec{
			Player:    you,
			Source:    src,
			Pred:      it.shows,
			Dest:      game.ZoneLibrary,
			HoldFound: true,
			Limit:     1,
			Reveal:    true,
			Shuffle:   true,
			TimeLimit: ScavengerHuntTimeLimit,
			Reason:    name + " — you have ten seconds to reveal a card with " + chosen + " in its art",
			ThenTail:  ctx.ItemTail(scavengerHuntFound),
		})
	})
}

// scavengerHuntFound is the rest of the visit once the search is over: a
// card revealed claims the prize. An on-disk key: never renamed, never
// reused.
var scavengerHuntFound = CardTail("scavenger-hunt/found", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return scavengerHuntPrize.Run(ctx)
})

// scavengerHuntPrize is the prize (CR 702.159b), in printed order, each
// later instruction waiting for the sticker question: {TK}{TK}, the
// sticker, then sacrifice this Attraction and open an Attraction, then the
// claim is announced (game.EventClaimPrize). An on-disk key.
var scavengerHuntPrize = RegisterThenSteps("then-steps/scavenger-hunt-prize",
	GetTickets{N: 2},
	PutASticker{},
	Instruction(func(ctx *Context) error { return SacrificeThisIfStillOnBattlefield(ctx.Game, ctx.Item) }),
	OpenAttractions{N: 1},
	Instruction(func(ctx *Context) error {
		ctx.Game.ClaimPrizeForEffect(ctx.Item.Controller, ctx.Item.SourceCardID)
		return nil
	}),
)
