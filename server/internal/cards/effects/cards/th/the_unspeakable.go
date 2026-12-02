package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Unspeakable — Legendary Creature — Spirit {6}{U}{U}{U}, 6/7 (Champions
// of Kamigawa, #5603):
//
//	"Flying, trample
//	 Whenever The Unspeakable deals combat damage to a player, you may return
//	 target Arcane card from your graveyard to your hand."
//
// Soulshift's optional return with an Arcane clause.
func init() {
	const label = "The Unspeakable — return target Arcane card from your graveyard to your hand"
	effects.Register(effects.Spec{
		OracleID:        "64e413c9-96e5-43c3-a182-84d53fef4327",
		Name:            "The Unspeakable",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "trample"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.Optional(effects.WheneverThisDealsCombatDamageToAPlayer(label, effects.ReturnFirstLegalGraveyardTargetToHand),
					"The Unspeakable — return an Arcane card from your graveyard to your hand?"),
				effects.TargetCardInGraveyard("target Arcane card from your graveyard", effects.YouOwn(), effects.HasSubtype("Arcane"))),
		},
	})
}
