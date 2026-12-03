package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Puresteel Angel — Artifact Creature — Angel {8}, 4/4 (Mystery Booster 2 playtest, #6479):
//
//	"Flying, indestructible
//	 When Puresteel Angel enters, exile all artifacts that aren't colorless.
//	 Whenever Puresteel Angel deals combat damage to a player, you get an emblem
//	 with "If you would lose the game, instead your life total becomes 20, shuffle
//	 your graveyard into your library, you lose all poison counters, and you lose
//	 this emblem.""
//
// The enter trigger is ExileAllMatching over artifacts that are not colourless
// (the Angel itself is colourless and stays). The emblem hosts a game-action
// replacement of losing the game (CR 614.1a, game.ReplaceLoseGameReset…): the
// loss never happens (CR 614.6), the emblem is gone after one use, and the
// player's life total becomes 20.
//
// No simplification.
func init() {
	const emblemText = "If you would lose the game, instead your life total becomes 20, shuffle your graveyard into your library, you lose all poison counters, and you lose this emblem."
	effects.Register(effects.Spec{
		OracleID:        "be58eb0f-97c9-4b16-af86-d76bf85996d8",
		Name:            "Puresteel Angel",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "indestructible"},
		Purpose:         game.Purpose{Sweep: game.Sweep{Matches: game.SweepArtifacts, How: game.SweepExile, Partial: true}},
		Emblem: &effects.EmblemSpec{
			Label: "Puresteel Angel emblem",
			Text:  emblemText,
			GameActionReplacements: []game.GameActionReplacement{
				{Kind: game.ReplaceLoseGameResetLifeShuffleGraveyardNoPoisonLoseEmblem, Life: 20},
			},
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Puresteel Angel — exile all artifacts that aren't colorless",
				effects.Do(effects.ExileAllMatching{Match: effects.And(effects.Artifact(), effects.Not(effects.Colorless()))})),
			effects.WheneverThisDealsCombatDamageToAPlayer("Puresteel Angel — you get an emblem",
				effects.Do(effects.CreateEmblem{})),
		},
	})
}
