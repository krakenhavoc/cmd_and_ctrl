package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Parallel Thoughts — Enchantment {3}{U}{U} (Scourge, S82 gap batch d029,
// #5608):
//
//	"When this enchantment enters, search your library for seven cards, exile
//	 them in a face-down pile, and shuffle that pile. Then shuffle your
//	 library.
//	 If you would draw a card, you may instead put the top card of the pile
//	 you exiled into your hand."
//
// The search is Kaho's linked exile, unconditional (CR 701.23d: seven cards, or
// all of a smaller library), face down and visible to its controller (CR
// 406.3a), with the shuffle after it. The pile is the cards exiled with this
// enchantment object (CR 607.2a), and "the top card of a shuffled pile" is a
// card drawn at random from it through the game's persisted random stream, which
// is the same distribution. The draw replacement (CR 614.1a) is optional, is
// offered only while the pile has a card, and a card that was put into the hand
// this way was never drawn (CR 121.1).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2daee7cb-6736-4aa6-9921-0371c1abe69f",
		Name:         "Parallel Thoughts",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Parallel Thoughts — search your library for seven cards, exile them in a face-down pile, and shuffle that pile, then shuffle your library",
				func(g *game.Game, item *game.StackItem) error {
					ref, ok := g.SourceObjectForEffect(item)
					if !ok {
						return nil
					}
					ctx := effects.NewContext(g, item)
					// The face-down pile is a pile (CR 700.3): count it for the turn's tally (#6175).
					effects.NotePileOrGuess(ctx)
					return effects.SearchLibrary{
						Player:   item.Controller,
						Dest:     game.ZoneExile,
						Limit:    7,
						Shuffle:  true,
						FaceDown: game.FaceDownHidden,
						LinkTo:   game.PermissionCardRef(ref),
						Source:   item.SourceCardID,
						Reason:   "Parallel Thoughts — search your library for seven cards",
					}.Apply(ctx)
				}),
		},
		Replacements: []game.ReplacementEffect{{
			Watches:  []game.EventKind{game.EventDrawCard},
			Optional: true,
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if ev.Kind != game.RepEventDraw || ev.DrawCount <= 0 || src == nil || ev.DrawPlayer != src.Controller {
					return false
				}
				return len(parallelThoughtsPile(g, src.InstanceID)) > 0
			},
			DrawInstead: game.RegisterDrawInstead("parallel-thoughts-top-of-pile", parallelThoughtsTakeTop),
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			PromptQuestion: "Parallel Thoughts — instead of drawing a card, put the top card of the pile you exiled into your hand?",
			Label:          "Parallel Thoughts: put the top card of the pile into your hand instead of drawing",
		}},
	})
}

// parallelThoughtsPile is the cards exiled with this Parallel Thoughts object.
func parallelThoughtsPile(g *game.Game, source uuid.UUID) []uuid.UUID {
	ref, ok := g.PermanentRefForEffect(source)
	if !ok {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(ref)) {
		ids = append(ids, c.InstanceID)
	}
	return ids
}

// parallelThoughtsTakeTop is the substitute for the draw: the top card of the
// shuffled pile, a card at random from it, goes to the hand, then the draw's
// remaining instruction runs.
func parallelThoughtsTakeTop(g *game.Game, drawer, source uuid.UUID, done game.DrawDone) error {
	ctx := effects.KeyedContext(g, drawer, source)
	if pick := g.ChooseAtRandomForEffect(effects.RandomDraw(ctx), parallelThoughtsPile(g, source), 1); len(pick) > 0 {
		if err := (effects.BounceToHand{Target: pick[0]}).Apply(ctx); err != nil {
			return err
		}
	}
	return done.Run(g)
}
