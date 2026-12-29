package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ultron the Annihilator — Legendary Artifact Creature — Robot Villain
// {3}{B}{B}, 3/4 (Marvel Super Heroes Commander, #4455):
//
//	"Flying
//	 Whenever Ultron enters or attacks, create a 2/2 colorless Robot Villain
//	 artifact creature token.
//	 Whenever another artifact is put into your graveyard from the battlefield
//	 or an artifact card is put into your graveyard from anywhere other than
//	 the battlefield, each opponent loses 1 life."
//
// The token is Age of Ultron's Robot Villain template. The drain is
// per artifact, one trigger each (WhenAnotherArtifactIsPutIntoYourGraveyard,
// #4721), and a token artifact dying counts because it is put into the
// graveyard before it ceases to exist (CR 111.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "33f2c6cb-f864-4bee-b365-aedf33fbedf5",
		Name:            "Ultron the Annihilator",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			// #8698: the attack half, declared so the bot prices its own attack.
			effects.TriggerWithPurpose(effects.WhenThisEntersOrAttacks("Ultron the Annihilator — create a 2/2 Robot Villain artifact creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 colorless Robot Villain artifact"), N: 1})),
				game.Purpose{Fires: game.FiresSelfAttacks, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 2, CreatureTokenToughness: 2}),
			effects.GraveyardMovesOnly(effects.WhenAnotherArtifactIsPutIntoYourGraveyard("Ultron the Annihilator — each opponent loses 1 life",
				effects.Do(effects.EachOpponentLosesLife{N: 1}))),
		},
	})
}
