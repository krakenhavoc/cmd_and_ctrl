package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Alora, Cheerful Scout — Legendary Creature — Halfling Rogue Scout
// {3}{G}{U}, 4/4 (Alchemy: Baldur's Gate, S82 GAP7 f113, #6479):
//
//	"Whenever you attack, up to one target attacking creature can't be
//	 blocked this turn. At the beginning of the next end step, return that
//	 creature to its owner's hand. If you do, it perpetually gets +1/+1."
//
// Alora, Merry Thief's attack trigger with a different rider: the delayed
// return, and only a creature that really reached a hand takes the
// perpetual +1/+1 (S7-04), which then follows the card into every zone.
//
// No simplification.
func init() {
	const label = "Alora, Cheerful Scout — up to one target attacking creature can't be blocked this turn; return it to its owner's hand at the beginning of the next end step"
	effects.Register(effects.Spec{
		OracleID:     "73a2ed6f-6506-4287-9eb0-62269f5b2166",
		Name:         "Alora, Cheerful Scout",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Gap7AttackingCreatureTrigger("Alora, Cheerful Scout", label,
				effects.Gap7ReturnThenPerpetual("delayed/gap7-f113-alora-scout-return", "Alora, Cheerful Scout", game.ModifyPTMod(1, 1))),
		},
	})
}
