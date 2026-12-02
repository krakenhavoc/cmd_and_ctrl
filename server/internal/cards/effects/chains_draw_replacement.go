package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// chains_draw_replacement.go — the draw replacement Chains of
// Mephistopheles prints and Magus of the Chains reprints on a creature
// (S82 #6479):
//
//	"If a player would draw a card except the first one they draw in each
//	 of their draw steps, that player discards a card instead. If the player
//	 discards a card this way, they draw a card. If the player doesn't
//	 discard a card this way, they mill a card."
//
// A draw replacement on every player's draws but the first of their own draw
// step (the shared first-draw tally Notion Thief reads, CR 504.1 / CR
// 121.2). Its body is a DrawInstead (game/draw_modified.go): the replaced
// draw is cancelled and its drawer is asked to discard a card (CR 701.9a;
// an empty hand asks nothing). If a card really reached the graveyard, the
// drawer draws a card as the MODIFIED event (DrawDone.DrawModified, CR
// 614.5): this replacement does not apply to it again, every other draw
// replacement still may. If nothing was discarded (an empty hand, or a
// replacement kept the card out of the graveyard), the drawer mills a card
// (CR 701.17a), and the rest of the replaced instruction goes on.
//
// The registered keys keep Chains of Mephistopheles' names: they are
// on-disk identities, shared by every card that prints the text.
func ChainsDrawReplacement(name string) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches: []game.EventKind{game.EventDrawCard},
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if ev.Kind != game.RepEventDraw || ev.DrawCount <= 0 || src == nil {
				return false
			}
			if g.PlayerByIDForEffect(ev.DrawPlayer) == nil {
				return false
			}
			return !g.FirstDrawInOwnDrawStepForEffect(ev.DrawPlayer)
		},
		DrawInstead: chainsDrawInstead,
		Controller: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) uuid.UUID {
			return ev.DrawPlayer
		},
		Label: name + ": discard a card instead; if you do, draw a card, otherwise mill a card",
	}
}

var chainsDrawInstead = game.RegisterDrawInstead("chains-of-mephistopheles", chainsOfMephistophelesInstead)

// chainsOfMephistophelesInstead asks the drawer for the discard.
func chainsOfMephistophelesInstead(g *game.Game, drawer, source uuid.UUID, done game.DrawDone) error {
	question := "Chains of Mephistopheles — discard a card instead of drawing"
	if c, ok := g.LookupCardForEffect(source); ok && c.Name != "" {
		question = c.Name + " — discard a card instead of drawing"
	}
	return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
		Player:   drawer,
		Source:   source,
		N:        1,
		Question: question,
	}, chainsOfMephistophelesDiscarded, []uuid.UUID{done.Park(g)})
}

// chainsOfMephistophelesDiscarded draws as the modified event when a card
// was discarded, and mills a card when not. An on-disk key.
var chainsOfMephistophelesDiscarded = game.RegisterDiscardThen("chains-of-mephistopheles/discarded",
	func(g *game.Game, r game.DiscardsDone) error {
		if len(r.Carry) == 0 {
			return nil
		}
		parked := game.DrawDoneByID(r.Carry[0])
		if r.Discarded.Discarded(r.Player) {
			return parked.DrawModified(g, game.DrawAfterRef{}, r.Source)
		}
		return g.MillToZoneKeyedForEffect(r.Player, 1, game.ZoneGraveyard, game.MillUntil{},
			game.KeyedTail{Ref: chainsOfMephistophelesMilled, Player: r.Player, Source: r.Source, Carry: r.Carry})
	})

// chainsOfMephistophelesMilled pays the rest of the draw once the mill has
// finished. An on-disk key.
var chainsOfMephistophelesMilled = game.RegisterTail("chains-of-mephistopheles/milled", func(g *game.Game, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	return game.DrawDoneByID(o.Tail.Carry[0]).Run(g)
})
