package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Devoted Sultai — Creature — Snake Druid {2}{G}, 3/3 (Unknown Event, S82
// gap7 f055, #6479):
//
//	"When this creature enters, you may return target card from your
//	 graveyard with mana value X or less to your hand where X is your
//	 devotion to Sultai. (Each {U}, {B}, or {G} in the mana costs of
//	 permanents you control counts towards your devotion to those colors.)"
//
// Devoted Jeskai's mana-value-by-devotion clause over a card in your
// graveyard: X is read as the target is chosen and again as the trigger
// resolves. The "you may" is asked as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5bfef37f-a565-4cd7-ac69-abe9c387baba",
		Name:         "Devoted Sultai",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.Targeting(effects.WhenThisEnters("Devoted Sultai — return target card from your graveyard with mana value X or less to your hand",
				effects.ReturnFirstLegalGraveyardTargetToHand),
				effects.TargetCardInGraveyard("target card from your graveyard with mana value X or less", effects.YouOwn(), manaValueAtMostDevotion(effects.DevotionToSultai))),
				"Devoted Sultai — return a card from your graveyard to your hand?"),
		},
	})
}
