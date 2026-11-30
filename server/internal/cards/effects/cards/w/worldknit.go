package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Worldknit — Conspiracy (Conspiracy, #5557):
//
//	"(Start the game with this conspiracy face up in the command zone.)
//	 As long as every card in your card pool started the game in your library
//	 or in the command zone, lands you control have "{T}: Add one mana of any
//	 color.""
//
// The owner's decision (ADR 0227's 2026-11-30 amendment): on a C2 table the
// card pool is the deck the player submitted. As the deal begins the engine
// records whether any card of it started elsewhere (a sideboard card that is
// not a conspiracy, a companion, an Attraction or a sticker sheet,
// game.noteCardPoolAtStartLocked); while none did, lands you control have
// Chromatic Lantern's layer-6 mana grant.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "652f6d90-b158-4f9b-a15e-3e677905331d",
		Name:         "Worldknit",
		Completeness: effects.CompletenessFull,
		Grants:       []effects.AbilityGrant{effects.AnyColorManaGrant(worldknitGrant)},
		Static: []game.StaticAbility{effects.Labelled(effects.GrantAbilities(effects.LandsYouControlWhileYourCardPoolStartedInTheGame, worldknitGrant),
			"As long as every card in your card pool started the game in your library or in the command zone, lands you control have \"{T}: Add one mana of any color.\"")},
	})
}

// worldknitGrant is the granted bundle's key. An on-disk key.
const worldknitGrant = "worldknit/any-color"
