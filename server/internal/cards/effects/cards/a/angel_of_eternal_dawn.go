package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Angel of Eternal Dawn — Creature — Angel {2}{W}, 2/4 (Alchemy: Edge of
// Eternities, S82 GAP7 f096, #6479):
//
//	"Flying
//	 When this creature enters, it becomes day.
//	 It can't become night.
//	 Your opponents can't cast spells with mana value greater than the number
//	 of turns they have begun."
//
// The trigger sets the designation to day (CR 731.1). "It can't become
// night" is a static ability: while the Angel is on the battlefield the game
// refuses every change to night (Spec.CantBecomeNight, read where the
// designation changes), the turn-based check and any effect alike; a game
// already at night stays at night until it is made day. The cast restriction
// is Lavinia's mana-value ceiling, here the number of turns the caster has
// begun (Player.TurnsBegun counts the turn in progress and extra turns).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9fb2f004-96a4-49ba-9f62-ba60fa27c895",
		Name:            "Angel of Eternal Dawn",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		CantBecomeNight: true,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Angel of Eternal Dawn — it becomes day", effects.Do(effects.BecomeDay{})),
		},
		CastRestrictions: []game.CastRestriction{{
			Label: "Your opponents can't cast spells with mana value greater than the number of turns they have begun.",
			ManaValueCeiling: func(q game.CastQuery) (int, bool) {
				if !q.Game.IsOpponent(q.Controller, q.Source.Controller) {
					return 0, false
				}
				p := q.Game.PlayerByIDForEffect(q.Controller)
				if p == nil {
					return 0, false
				}
				return p.TurnsBegun, true
			},
		}},
	})
}
