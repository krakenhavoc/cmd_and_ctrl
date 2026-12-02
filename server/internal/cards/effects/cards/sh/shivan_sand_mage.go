package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Shivan Sand-Mage — Creature — Lizard Shaman {2}{R}{R}, 3/2 (Future Sight,
// #5594):
//
//	"When this creature enters, choose one —
//	 • Remove two time counters from target permanent or suspended card.
//	 • Put two time counters on target permanent with a time counter on it or
//	   suspended card.
//	 Suspend 4—{R}"
//
// A modal enters trigger whose two modes each carry their own target clause
// (Clockspinning's "permanent or suspended card": a permanent, or a card in
// exile with suspend and a time counter, CR 702.62b). Removing takes up to two
// counters off, and the last one coming off a suspended card is the suspend
// trigger's cast (CR 702.62a), as a permanent's last one sacrifices a vanishing
// permanent. Suspend is the engine's special action.
//
// No simplification.
func init() {
	sandMage := effects.WhenThisEnters("Shivan Sand-Mage — choose one",
		func(*game.Game, *game.StackItem) error { return nil })
	sandMage.Modes = effects.ChooseOne(
		effects.ModeDoing("Remove two time counters from target permanent or suspended card.",
			effects.OldD090PermanentOrSuspendedCard("target permanent or suspended card", false),
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.OldD090ChangeTimeCounters(item, ctx, -2)
			}),
		effects.ModeDoing("Put two time counters on target permanent with a time counter on it or suspended card.",
			effects.OldD090PermanentOrSuspendedCard("target permanent with a time counter on it or suspended card", true),
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.OldD090ChangeTimeCounters(item, ctx, 2)
			}),
	)
	effects.Register(effects.Spec{
		OracleID:       "3afe854a-7daa-4745-a5d9-04879e5d940a",
		Name:           "Shivan Sand-Mage",
		Completeness:   effects.CompletenessFull,
		SpecialActions: []game.SpecialAction{effects.Suspend(4, "{R}")},
		Triggered:      []game.TriggeredAbility{sandMage},
	})
}
