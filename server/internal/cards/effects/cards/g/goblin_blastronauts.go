package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblin Blastronauts — Creature — Goblin Employee {3}{R}{R}, 5/4
// (Unfinity, S82 gap11 k016, #6479):
//
//	"When this creature enters, open an Attraction."
//	"Whenever you roll a 6, you may copy the spell, ability, or Attraction
//	 visit that caused you to roll that die. You may choose new targets for
//	 the copy."
//
// Owner answer Q30 (a) (docs/rulings/un-readings.md, "Q30"): rolling to
// visit is a turn-based action that does not use the stack (CR 505.5,
// 701.52a), so the copy is of each visit ability that triggered from that
// roll (CR 702.159a), prize included; a spell or ability is copied from
// last-known information once it has left the stack (CR 608.2h). The
// cause rides the die-roll event (game.RollCause, roll_cause.go). "A 6" is
// the result of the roll, modifiers included (CR 706.2); the planar die
// has no numerical result (CR 901.9d) and never rolls one. The "you may"
// is asked as the trigger resolves (ADR 0197), and each copy offers new
// targets (CR 707.10c).
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d6581fa6-d2a2-4a19-8a7a-1de7e236e3bf",
		Name:            "Goblin Blastronauts",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"When a 6 is rolled to visit your Attractions at the start of your main phase, the copy is of each visit ability that roll set off, prize included."},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOpenAnAttraction("Goblin Blastronauts"),
			effects.Optional(effects.On(game.EventRollDie,
				func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return source != nil && ev.Actor == source.Controller && ev.PlanarFace == "" && ev.Amount+ev.Modifier == 6
				},
				"Goblin Blastronauts — copy what made you roll that 6",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					g.CopyRollCauseForEffect(item.Trigger.Event, item.Controller)
					return nil
				}),
				"Goblin Blastronauts — copy the spell, ability, or Attraction visit that made you roll that 6?"),
		},
	})
}
