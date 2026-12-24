package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hollowhenge Wrangler — Creature — Elemental {3}{G}{G}, 6/6 (Alchemy:
// Innistrad, S82 GAP7 batch f109, #6479):
//
//	"When Hollowhenge Wrangler enters the battlefield, seek a land card.
//	 Discard a land card: Conjure a card named Hollowhenge Beast into your
//	 hand. You may also activate this ability while Hollowhenge Wrangler
//	 is in your graveyard."
//
// The seek (seek.go, seam S7-03) takes one land card of the library at
// random into the hand. The activated ability is a free one whose cost is
// the discard; it works from the battlefield and from the graveyard (CR
// 113.6k's functions-from-another-zone shape, as Abzan Devotee's). The
// conjured Beast is a real Hollowhenge Beast, a 5/5 green Beast creature
// card owned by the player who conjured it (conjure.go, ADR 0099).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "38d924b8-5910-412f-898d-b06f4a513ca2",
		Name:         "Hollowhenge Wrangler",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1, TutorsLandToHand: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Hollowhenge Wrangler — seek a land card", effects.Do(effects.Seek{N: 1, Match: func(c game.Card) bool {
				return c.IsLand()
			}})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Discard a land card: Conjure a card named Hollowhenge Beast into your hand. You may also activate this ability while Hollowhenge Wrangler is in your graveyard.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Zones:   []game.ZoneKind{game.ZoneBattlefield, game.ZoneGraveyard},
			Cost: effects.DiscardCardsMatching(1, "a land card", func(c game.Card) bool {
				return c.IsLand()
			}),
			Effect: effects.Do(effects.CheckConjure("Hollowhenge Wrangler", effects.Conjure{
				Names: []string{"Hollowhenge Beast"}, Zone: game.ZoneHand,
			})),
		}},
	})
}
