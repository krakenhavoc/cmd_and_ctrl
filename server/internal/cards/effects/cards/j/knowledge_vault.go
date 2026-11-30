package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Knowledge Vault — Artifact {4} (Legends, S82 OLD b865, #5639):
//
//	"{2}, {T}: Exile the top card of your library face down.
//	 {0}: Sacrifice this artifact. If you do, discard your hand, then put all
//	 cards exiled with this artifact into their owners' hands.
//	 When this artifact leaves the battlefield, put all cards exiled with it
//	 into their owners' graveyards."
//
// Three linked abilities over one pile (CR 607.2a), Bomat Courier's and
// Gustha's Scepter's. The exile is face down and linked to this object. The
// {0} ability is an effect, not a cost: it sacrifices as it resolves, and only
// if that happens discards the hand and then returns the pile (so the pile is
// never discarded). The leaves-the-battlefield trigger then finds nothing
// left in exile after that, and otherwise puts every card still exiled with
// the Vault into its owner's graveyard.
//
// No simplification.
func init() {
	const name = "Knowledge Vault"
	effects.Register(effects.Spec{
		OracleID:     "77d3cc31-837a-408a-b7f8-5aa9de78e1b7",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{2}, {T}: Exile the top card of your library face down.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost()),
				Effect:  effects.OldB682ExileTopFaceDownLinked,
			},
			{
				Label:   "{0}: Sacrifice this artifact. If you do, discard your hand, then put all cards exiled with this artifact into their owners' hands.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.ManaCost("{0}"),
				Effect:  effects.OldB865KnowledgeVaultSacrifice,
			},
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisLeaves(name+" — put all cards exiled with this artifact into their owners' graveyards", effects.S82OldB761ExiledWithToGraveyards),
		},
	})
}
