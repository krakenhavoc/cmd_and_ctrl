package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Knight in _____ Armor — Creature — Human Knight Performer {1}{W}, 2/1
// (Unfinity, S82 S9-20, #6479):
//
//	"First strike
//	 As this creature enters, you may put a name sticker on it.
//	 This creature has protection from names that start with the same
//	 letter as a name sticker on it."
//
// The sticker is a CR 614.12 as-enters choice, asked from AsEnters as every
// "as this enters, choose" is, of the name stickers its owner has access to
// (CR 123.3; a player can put one only on an object they own, CR 123.3b).
// The protection is the engine's quality
// (game.ProtectionFromNameStickerLetters): its letters are read off the
// name stickers on the Knight when a protection check is made, so a name
// sticker another effect puts on it later counts too, and with none on it
// the Knight is protected from nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3fb59fc3-080b-4511-8a47-f7b21dc1532e",
		Name:            "Knight in _____ Armor",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", game.ProtectionFromNameStickerLetters},
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			ctx.Game.PutStickerForEffect(game.StickerRequest{
				Player:   card.Controller,
				Source:   card.InstanceID,
				Objects:  []uuid.UUID{card.InstanceID},
				Kinds:    []game.StickerKind{game.StickerName},
				Question: "You may put a name sticker on Knight in _____ Armor as it enters. Choose it, or none.",
			})
			return nil
		},
	})
}
