package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Embrace My Diabolical Vision — Scheme (Archenemy: Nicol Bolas, GAP7 batch
// f218, seam S7-19, #6479):
//
//	"When you set this scheme in motion, each player shuffles their hand and
//	 graveyard into their library. You draw seven cards, then each other player
//	 draws four cards."
//
// Echo of Eons' wheel (every player's hand and graveyard go into their own
// library as one exit and the library is shuffled, one seat at a time, and only
// once every shuffle has landed does the next step run) with a different
// ending: the archenemy draws seven, then each other player, in APNAP order,
// draws four (a draw limit lowers a player's count, CR 121.2).
//
// No simplification.
func init() {
	const name = "Embrace My Diabolical Vision"
	effects.Register(effects.Spec{
		OracleID:     "4fe9b57c-7743-46b5-b811-9766925e8bdf",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 7},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — each player shuffles their hand and graveyard into their library; you draw seven cards, then each other player draws four",
				func(g *game.Game, item *game.StackItem) error {
					players := effects.ApnapPlayers(g)
					return embraceShuffleEach(g, item.Controller, players, players)
				}),
		},
	})
}

// embraceShuffleEach is Embrace My Diabolical Vision's wheel: the head of
// `remaining` tucks their hand and graveyard into their own library as one
// exit and shuffles, then the next seat does, and once every seat in `all`
// has the controller draws seven and each other player four. It is recursive
// because a tuck can pause on a CR 903.9b prompt, so the continuation resolves
// against the game it is handed then; nothing but player IDs crosses it
// (Echo of Eons' discipline). `drawer` is the player who draws seven.
func embraceShuffleEach(g *game.Game, drawer uuid.UUID, remaining, all []uuid.UUID) error {
	if len(remaining) == 0 {
		return embraceDrawEach(g, drawer, all)
	}
	id, rest := remaining[0], remaining[1:]
	ids := append(effects.AllHandCardIDs(g, id), effects.EchoOfEonsGraveyardCardIDs(g, id)...)
	// Player is the seat that shuffles next, Carry the drawer, then the
	// roster, then the seats still to go; N is the roster's length.
	carry := append(append([]uuid.UUID{drawer}, all...), rest...)
	return g.TuckCardsToLibraryKeyedForEffect(ids, game.TuckOptions{},
		game.KeyedTail{Ref: embraceShuffleNext, Player: id, Carry: carry, N: len(all)})
}

// embraceShuffleNext is one seat's shuffle and the next seat's tuck. Set in init,
// because its body names itself through the next tuck. An on-disk key: never
// renamed, never reused.
var embraceShuffleNext game.TailRef

func init() {
	embraceShuffleNext = game.RegisterTail("then/embrace-my-diabolical-vision-shuffle-next", func(g *game.Game, o game.TailOutcome) error {
		if err := g.ShuffleLibraryForEffect(o.Tail.Player); err != nil {
			return err
		}
		if len(o.Tail.Carry) == 0 {
			return nil
		}
		drawer, list := o.Tail.Carry[0], o.Tail.Carry[1:]
		n := min(max(o.Tail.N, 0), len(list))
		return embraceShuffleEach(g, drawer, list[n:], list[:n])
	})
}

// embraceDrawEach is the second phase: `drawer` draws seven, then each other
// player in `all`, in order, draws four.
func embraceDrawEach(g *game.Game, drawer uuid.UUID, all []uuid.UUID) error {
	if err := g.DrawNForEffect(drawer, 7); err != nil {
		return err
	}
	for _, id := range all {
		if id == drawer {
			continue
		}
		if err := g.DrawNForEffect(id, 4); err != nil {
			return err
		}
	}
	return nil
}
