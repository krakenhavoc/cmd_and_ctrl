package cardso

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Orcish Squatters Avatar — Vanguard (MTGO Vanguard, hand -1, life -1):
//
//	"At the beginning of your first main phase, add {C} for each land
//	 target opponent controls."
//
// A trigger of a vanguard, working from its owner's command zone (CR 902.7,
// ADR 0232). The first main phase is the precombat main phase (CR 505.1a).
// It is not a mana ability (CR 605.1b: it triggers), so it uses the stack
// and targets an opponent as it goes there; the lands that player controls
// are counted as it resolves (CR 608.2h), and the mana, one {C} for each, is
// its owner's and empties at the end of the phase. An opponent who has gone
// by then adds nothing. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "092c3426-57dd-4c65-8579-89d9de76b5a2",
		Name:         "Orcish Squatters Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.On(game.EventBeginPrecombatMain, effects.ByYou,
				"Orcish Squatters Avatar — add {C} for each land target opponent controls",
				orcishSquattersAvatarAdd),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}

func orcishSquattersAvatarAdd(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetPlayer {
			continue
		}
		n := len(effects.PermanentsControlledByMatching(g, t.ID, effects.Land()))
		if n == 0 {
			return nil
		}
		return g.AddManaForEffect(item.Controller, item.SourceCardID, strings.Repeat("{C}", n))
	}
	return nil
}
