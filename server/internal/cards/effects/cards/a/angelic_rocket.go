package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Angelic Rocket — Host Artifact Creature — Angel {8}, 4/4 (Unstable,
// #6479 f152):
//
//	"Flying
//	 When this creature enters, you may destroy target nonland permanent."
//
// A host (S7-09, game/augment.go): the enters trigger is its host
// ability. The target is chosen as the trigger goes on the stack and
// re-checked as it resolves (CR 608.2b); the "may" is asked then.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "dd0412ee-6c14-4cfc-95d8-942a2392111a",
		Name:            "Angelic Rocket",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Purpose:         game.Purpose{Answers: game.AnswerRemove, EntersDestroys: "artifact,battle,creature,enchantment,planeswalker"}, // #8050
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.Optional(effects.Targeting(effects.WhenThisEnters("Angelic Rocket — you may destroy target nonland permanent", effects.DestroyFirstLegalTarget),
				effects.TargetPermanent("target nonland permanent", effects.Nonland())),
				"Angelic Rocket — destroy target nonland permanent?")),
		},
	})
}
