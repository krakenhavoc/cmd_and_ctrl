package cardsd

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dawn Elemental — Creature — Elemental {W}{W}{W}{W}, 3/3 (Scourge, S82
// older-set gap d026, #5608):
//
//	"Flying
//	 Prevent all damage that would be dealt to this creature."
//
// Champion Lancer's prevention replacement without its source restriction:
// every damage event whose target is this creature is cancelled (CR 615.1a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "307421ed-aa59-4518-a0eb-689c60d7b709",
		Name:            "Dawn Elemental",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Replacements: []game.ReplacementEffect{{
			Watches:         []game.EventKind{game.EventDealDamage},
			Prevention:      true,
			PreventionNames: game.PreventionNamesRecipient, // CR 801.13b
			PreventsAll:     true,
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
				return ev.Kind == game.RepEventDamage && ev.DamageTarget == src.InstanceID
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.Cancel()
				return nil
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Dawn Elemental — prevent all damage that would be dealt to it",
		}},
	})
}
