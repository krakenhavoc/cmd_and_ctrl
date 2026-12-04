package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dauntless Escort Avatar — Vanguard (MTGO Vanguard, hand +1, life +1):
//
//	"Creatures you control have exalted. (Whenever a creature you control
//	 attacks alone, it gets +1/+1 until end of turn for each instance of
//	 exalted among permanents you control.)"
//
// A layer-6 keyword grant from the command zone (CR 902.7, ADR 0232). The
// vanguard is not a permanent, so it adds no instance of exalted itself.
// No simplification.
func init() {
	grant := effects.KeywordGrant(effects.CreaturesYouControl, game.KeywordExalted)
	grant.Label = "Creatures you control have exalted."
	effects.Register(effects.Spec{
		OracleID:     "6df0021c-4ba3-47fd-bf5f-c0c9c393e49f",
		Name:         "Dauntless Escort Avatar",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{grant},
	})
}
