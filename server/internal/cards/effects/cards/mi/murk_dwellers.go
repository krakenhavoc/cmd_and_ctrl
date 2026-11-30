package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Murk Dwellers — Creature — Zombie {3}{B}, 2/2 (The Dark, S82 OLD b859, #5638):
//
//	"Whenever this creature attacks and isn't blocked, it gets +2/+0 until end of combat."
//
// The trigger fires once blockers are declared and nothing blocked it (CR 509.1h); the bonus lasts to
// the end of that combat (CR 511.3), not the turn, so a second combat phase starts without it. A
// Dwellers that left the battlefield, or came back as a new object, gets nothing (CR 400.7).
//
// No simplification.
func init() {
	const label = "Murk Dwellers — +2/+0 until end of combat"
	effects.Register(effects.Spec{
		OracleID:     "00358a89-2058-448b-a2fd-389f639ba2da",
		Name:         "Murk Dwellers",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenAttacksAndIsNotBlockedEffect(label, func(g *game.Game, item *game.StackItem, _ uuid.UUID) error {
				ctx := effects.NewContext(g, item)
				d, ok := effects.DurationUntilEndOfCombat(ctx)
				if !ok || !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
					return nil
				}
				return effects.ScopedEffectFor{
					Target:   item.SourceCardID,
					Mods:     []game.Mod{game.ModifyPTMod(2, 0)},
					Duration: d,
					Label:    label,
				}.Apply(ctx)
			}),
		},
	})
}
