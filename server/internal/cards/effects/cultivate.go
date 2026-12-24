package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cultivate — "Search your library for up to two basic land cards,
// reveal those cards, put one onto the battlefield tapped and the
// other into your hand, then shuffle."
//
// Two sequential searches rather than one, because the two halves go
// to different zones and the primitive has one destination. The
// first defers its shuffle so the second still sees the library;
// the second shuffles, which is the single shuffle the rules ask
// for. The second is CHAINED off the first via Then — it cannot run
// on the line below, because the first search returns while its
// prompt is still open, and a second prompt opened at that moment
// would offer a card the player is in the middle of taking.
//
// "Up to two" (#2942, #3053): a search for a basic land has a stated
// quality, so the searcher may find fewer than printed whatever is in
// the library (CR 701.23b) and neither half sets Optional — Optional
// is for "you MAY search", which Cultivate does not say. Each half
// therefore prompts even when only one match is left, so the searcher
// can take two, one (to the battlefield or to the hand, their choice
// of half) or none. Before #2942 the second half took the last basic
// without asking, and a declined first half still forced a pick on
// the second. With exactly one basic in the library the first prompt
// offers it for the battlefield and, if declined, the second offers it
// for the hand. An empty library no-ops both halves but still
// shuffles.
//
// The land enters the battlefield TAPPED because Cultivate says so
// (SearchLibrary.TappedOnEntry). Since #263 the fetched land's own
// enters-tapped clause runs as well, so a Cultivated checkland is
// tapped for the printed reason on top of this one.
func init() {
	Register(Spec{
		OracleID:     "8b755881-a72d-4e21-a369-d2924eb4585a",
		Name:         "Cultivate",
		Purpose:      game.Purpose{SearchesLibrary: true, Lands: 1, Tutors: 1, TutorsLandToHand: 1, Answers: game.AnswerValue},
		Completeness: CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *Context) error {
			return CultivateSearch(ctx, "Cultivate")
		},
	})
}

// cultivateSearch is the shared "up to two basic land cards, one onto
// the battlefield tapped and the other into your hand" resolution,
// used by Cultivate and Kodama's Reach (#2942).
func CultivateSearch(ctx *Context, name string) error {
	return TwoLandSearch(ctx, name, "basic land", IsBasicLand, cultivateHandHalf(name))
}

// twoLandSearch is cultivateSearch over any land predicate: one `what`
// onto the battlefield tapped, then the `hand` tail (a landToHandTail)
// for the other and the shuffle. Claim Territory's "up to two basic
// Forest cards" is the other caller.
func TwoLandSearch(ctx *Context, name, what string, pred func(game.Card) bool, hand game.TailRef) error {
	controller := ctx.Controller()
	source := ctx.Source()
	return SearchLibrary{
		Player:        controller,
		Source:        source,
		Predicate:     pred,
		Dest:          game.ZoneBattlefield,
		Limit:         1,
		Reveal:        true,
		Shuffle:       false,
		TappedOnEntry: true,
		Reason:        name + " — " + what + " onto the battlefield tapped",
		// #4253 slice 4: the hand half is a registered tail, so the first
		// land's entry question is a restore point.
		ThenTail: game.KeyedTail{Ref: hand, Player: controller, Source: source},
	}.Apply(ctx)
}

// The hand half of the two cards that share cultivateSearch: one key each,
// since the prompt names the card. On-disk keys.
var (
	cultivateHandSearch    = CultivateHandTail("cultivate/basic-land-to-hand", "Cultivate")
	kodamasReachHandSearch = CultivateHandTail("kodamas-reach/basic-land-to-hand", "Kodama's Reach")
)

func CultivateHandTail(key, name string) game.TailRef {
	return LandToHandTail(key, name, "basic land", IsBasicLand)
}

// landToHandTail registers the hand half of a two-land search under
// `key`: one `what` into your hand, then the shuffle.
func LandToHandTail(key, name, what string, pred func(game.Card) bool) game.TailRef {
	return game.RegisterTail(key, func(g *game.Game, o game.TailOutcome) error {
		return g.SearchLibraryThenForEffect(game.SearchLibrarySpec{
			Player:  o.Tail.Player,
			Source:  o.Tail.Source,
			Pred:    pred,
			Dest:    game.ZoneHand,
			Limit:   1,
			Reveal:  true,
			Shuffle: true,
			Reason:  name + " — " + what + " into your hand",
		})
	})
}

func cultivateHandHalf(name string) game.TailRef {
	if name == "Kodama's Reach" {
		return kodamasReachHandSearch
	}
	return cultivateHandSearch
}
