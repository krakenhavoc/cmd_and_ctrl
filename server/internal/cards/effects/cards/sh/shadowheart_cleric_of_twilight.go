package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shadowheart, Cleric of Twilight — Legendary Creature — Human Elf Cleric {1}{B}{G}, 4/4 (Baldur's Gate
// Heroes, Alchemy):
//
//	"Deathtouch
//	 Shadowheart, Cleric of Twilight can't be blocked by creatures with power 2
//	 or less.
//	 At the beginning of your end step, Shadowheart deals 1 damage to each
//	 player.
//	 Whenever you lose life during your turn, put a +1/+1 counter on
//	 Shadowheart."
//
// The end-step clause is one damage event from this creature to each player
// in turn order (CR 120.3), the controller included. The evasion is a block rule read as blockers are declared (Brushfire
// Elemental's). The second ability triggers once per loss, on your own turn
// only.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "622ac20e-593a-4ef5-80b1-e717ba431b5a",
		Name:            "Shadowheart, Cleric of Twilight",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedBy(effects.OnSelf(), effects.PowerLE(2), "creatures with power 2 or less"),
		},
		Triggered: []game.TriggeredAbility{
			effects.OldF089ShadowheartEndStep("Shadowheart, Cleric of Twilight"),
			effects.OldF089YouLoseLifeOnYourTurn("Shadowheart, Cleric of Twilight — put a +1/+1 counter on it",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
	})
}
