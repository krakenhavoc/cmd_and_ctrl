package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Firestorm Phoenix — {4}{R}{R} Creature — Phoenix 3/2 (Legends):
//
//	"Flying
//	 If this creature would die, return it to its owner's hand instead.
//	 Until that player's next turn, that player plays with that card
//	 revealed in their hand and can't play it."
//
// The second paragraph is one CR 614.1a replacement of the Phoenix's own
// move from the battlefield to a graveyard (CR 700.4). The modified event
// is the return to its owner's hand and then the lock: the card is shown
// to every player (CR 701.20a) and its owner can't cast it, until that
// player's next turn begins (CR 611.2a). The lock is declared on the move
// and written once the card is in the hand
// (game.LockHandCardAfterReplacedMoveForEffect, game/hand_card_lock.go),
// pinned to the card as that object, so it ends early if the card leaves
// the hand (CR 400.7). It never died, so nothing that watches a death
// triggers. A token copy returned to a hand ceases to exist (CR 111.7)
// and locks nothing.
//
// No simplification.
func init() {
	const label = "Firestorm Phoenix: return it to its owner's hand instead of dying; revealed and unplayable until that player's next turn"
	effects.Register(effects.Spec{
		OracleID:        "5653b40f-c566-4a14-b188-a9268ea36218",
		Name:            "Firestorm Phoenix",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventZoneMove},
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
				return src != nil && ev.Kind == game.RepEventMove && ev.CardID == src.InstanceID &&
					ev.OldZone == game.ZoneBattlefield && ev.NewZone == game.ZoneGraveyard
			},
			Replace: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) error {
				ev.NewZone = game.ZoneHand
				ev.NewZoneOwner = uuid.Nil
				return g.LockHandCardAfterReplacedMoveForEffect(ev, src.InstanceID, "Firestorm Phoenix")
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			SelfReplacement: true,
			Label:           label,
			RowLabel:        "If this creature would die, return it to its owner's hand instead. Until that player's next turn, that player plays with that card revealed in their hand and can't play it.",
		}},
	})
}
