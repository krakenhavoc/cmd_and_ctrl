package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chancellor of the Mulligan — Artifact Creature — Phyrexian Construct {7},
// 7/7 (Unknown Event, S82 gap7 f053, #6479):
//
//	"You may reveal this card from your opening hand. If you do, at the
//	 beginning of the first upkeep, shuffle it into your library and draw a
//	 card.
//	 Menace
//	 When Chancellor of the Mulligan enters the battlefield, draw three
//	 cards. When you do, any number of target players mulligan. (They
//	 shuffle their hand into their library, then draw that many cards and
//	 put one of them on the bottom of their library.)"
//
// The reveal is the Chancellor seam (RevealFromOpeningHand, CR 103.6): a yes
// arms a delayed trigger for the first upkeep, whoever's it is, that shuffles
// the card into its owner's library if it is still in their hand, and draws.
// "When you do" is a reflexive trigger (CR 603.12) whose targets, any number
// of players, are chosen as it goes on the stack.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "1260e17d-0a78-47e3-b1a6-5c1abe2a456a",
		Name:            "Chancellor of the Mulligan",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		OpeningHand: effects.RevealFromOpeningHand(game.RevealAtTheFirstUpkeep,
			"Chancellor of the Mulligan — shuffle it into your library and draw a card",
			chancellorOfTheMulliganFirstUpkeep),
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Chancellor of the Mulligan — draw three cards. When you do, any number of target players mulligan",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.DrawCards{Player: item.Controller, N: 3}).Apply(ctx); err != nil {
						return err
					}
					return effects.WhenYouDo("Chancellor of the Mulligan — any number of target players mulligan",
						chancellorOfTheMulliganMulligan).Apply(ctx)
				}),
		},
	})
}

// chancellorOfTheMulliganFirstUpkeep is the revealed card's delayed trigger:
// it shuffles itself into its owner's library when it is still in their hand
// (the card moved nowhere else), then that player draws a card.
var chancellorOfTheMulliganFirstUpkeep = game.SimpleDelayedBody("chancellor-of-the-mulligan/first-upkeep",
	func(g *game.Game, item *game.StackItem) error {
		c, ok := g.LookupCardForEffect(item.SourceCardID)
		if !ok {
			return nil
		}
		z := g.FindCardZoneForEffect(item.SourceCardID)
		if z == nil || z.Kind != game.ZoneHand {
			return nil
		}
		return g.TuckCardsToLibraryKeyedForEffect([]uuid.UUID{item.SourceCardID}, game.TuckOptions{},
			game.KeyedTail{Ref: chancellorOfTheMulliganShuffleDraw, Player: c.Owner, Source: item.SourceCardID})
	})

// chancellorOfTheMulliganShuffleDraw is "shuffle it into your library and draw
// a card", once the card has reached the library. An on-disk key.
var chancellorOfTheMulliganShuffleDraw = game.RegisterTail("then/chancellor-of-the-mulligan-shuffle-draw",
	func(g *game.Game, o game.TailOutcome) error {
		if len(o.IDs) == 0 {
			return nil
		}
		if err := g.ShuffleLibraryForEffect(o.Tail.Player); err != nil {
			return err
		}
		return g.DrawNForEffect(o.Tail.Player, 1)
	})

// chancellorOfTheMulliganMulligan is the reflexive trigger's body: each
// targeted player mulligans.
var chancellorOfTheMulliganMulligan = game.ReflexiveBody("chancellor-of-the-mulligan/mulligan",
	effects.SimpleBody(func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		var players []uuid.UUID
		for _, t := range ctx.LegalTargets() {
			if t.Kind == game.TargetPlayer {
				players = append(players, t.ID)
			}
		}
		return effects.MulliganPlayersFrom(g, item.SourceCardID, players)
	}),
	func(uuid.UUID, game.EffectParams) *game.TargetSpec {
		return effects.TargetPlayer("any number of target players").WithCount(0, 0)
	})
