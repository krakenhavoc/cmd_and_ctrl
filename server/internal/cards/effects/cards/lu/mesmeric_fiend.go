package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mesmeric Fiend — Creature — Nightmare Horror {1}{B}, 1/1 (Torment, S82 gap d004,
// #5612):
//
//	"When this creature enters, target opponent reveals their hand and you choose a
//	 nonland card from it. Exile that card.
//	 When this creature leaves the battlefield, return the exiled card to its
//	 owner's hand."
//
// Brain Maggot's reveal-and-exile with the card linked to this object (CR 607.2a),
// and Wormfang Behemoth's separate leaves trigger returning what is still linked,
// so a Fiend that left before its enters ability resolved leaves the card exiled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fb46b300-8a39-40d2-8bc7-31b90c822e22",
		Name:         "Mesmeric Fiend",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Mesmeric Fiend — target opponent reveals their hand; you choose a nonland card from it and exile it",
					effects.NullSummonerExileFromHand),
				effects.TargetPlayer("target opponent", effects.Opponent())),
			effects.S82OldB627ReturnLinkedExiledCardsToHand("Mesmeric Fiend — return the exiled card to its owner's hand"),
		},
	})
}
