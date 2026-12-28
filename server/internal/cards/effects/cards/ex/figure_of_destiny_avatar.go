package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Figure of Destiny Avatar — Vanguard (MTGO Vanguard, hand +0, life +3):
//
//	"{X}: Put a +1/+1 counter on target creature with fewer than X +1/+1
//	 counters on it."
//
// An activated ability of a vanguard, activated from its owner's command
// zone (CR 902.7, ADR 0232). X is announced before the target is chosen
// (CR 601.2b-c via CR 602.2b), and the target's +1/+1 counters are counted
// at announce and again as the ability resolves (CR 608.2b): a creature
// that reached X counters in response is an illegal target. Any creature,
// an opponent's too. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4920fd37-35d5-4e31-a6b8-3fb7492aaa38",
		Name:         "Figure of Destiny Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}: Put a +1/+1 counter on target creature with fewer than X +1/+1 counters on it.",
			Zones:   effects.VanguardZone,
			Cost:    effects.ManaCost("{X}"),
			Targets: effects.Beneficial(effects.TargetCreature("target creature with fewer than X +1/+1 counters on it").WithPlusOneCountersLessThanX()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.PutPlusOneCounterOnTheTarget(effects.NewContext(g, item))
			},
		}},
	})
}
