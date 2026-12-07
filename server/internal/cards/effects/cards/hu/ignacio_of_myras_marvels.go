package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ignacio of Myra's Marvels — Legendary Creature — Lizard Performer
// {2}{R}{R}, 4/3 (Unfinity, S82 seam S8-22, GAP8 batch g037, #6479):
//
//	"As Ignacio of Myra's Marvels enters, choose armor, blood, book, bottle,
//	 fang, fire, scroll, spear, sword, or water.
//	 Whenever you cast a spell with the chosen object in its art, create two
//	 Treasure tokens.
//	 Partner (You can have two commanders if both have partner.)"
//
// The choice is a CR 614.12 one made as it enters (ChooseOptionAsEnters),
// stored on the permanent. Each object is a Scryfall Tagger illustration tag
// of the same slug, answered from the checked-in art_tags.json (owner answer
// Q15 (b)): a spell triggers when its printed artwork is in that tag's list,
// for the face it was cast as on a double-faced card. A spell whose artwork
// Tagger has not tagged, a copy of a spell, a face-down spell and a card with
// no printing show nothing. Partner is a deck-construction rule and needs
// nothing on the card.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "45945f99-b5a0-48b6-8a99-a3e0b97a27a6",
		Name:         "Ignacio of Myra's Marvels",
		Completeness: effects.CompletenessFull,
		AsEnters: effects.ChooseOptionAsEnters("Ignacio of Myra's Marvels",
			"armor", "blood", "book", "bottle", "fang", "fire", "scroll", "spear", "sword", "water"),
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.YouCastASpellWithTheChosenArt,
				"Ignacio of Myra's Marvels — create two Treasure tokens",
				effects.Do(effects.CreateToken{Template: effects.TreasureToken(), N: 2})),
		},
	})
}
