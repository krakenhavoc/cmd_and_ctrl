package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Yahenni, Slayer — Legendary Creature — Aetherborn Vampire {2}{B}, 2/2
// (Unknown Event playtest, gap7 f046, #6479):
//
//	"Vanishing 4
//	 Whenever an opponent attacks a player with a lower life total than
//	 them, the attacking player loses 3 life and you proliferate."
//
// Vanishing 4 is the shared entry replacement and upkeep and last-counter
// triggers (CR 702.63). The second ability triggers once for each opponent
// of Yahenni's controller who attacks a player (any player, planeswalkers
// and battles aside, CR 508.3e) with a lower life total than their own, once
// per combat for each player attacked (the per-player batch guard, CR
// 603.2c), judged as the attack is declared; the attacker loses 3 life and
// Yahenni's controller proliferates as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8bf954ad-c855-48b2-bbf7-63b45e7d2bc3",
		Name:         "Yahenni, Slayer",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.Cmdr2B17VanishingEntry(4)},
		Triggered: append(effects.Cmdr2B17VanishingTriggers(), game.TriggeredAbility{
			OncePerBatch: true,
			BatchKey:     effects.PerPlayer,
			Key:          "Yahenni, Slayer — the attacking player loses 3 life and you proliferate",
			Watches:      []game.EventKind{game.EventAttack},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				defender := effects.AttackedPlayer(g, ev)
				if defender == uuid.Nil || ev.Actor == uuid.Nil || ev.Actor == source.Controller {
					return false
				}
				atk, def := g.PlayerByIDForEffect(ev.Actor), g.PlayerByIDForEffect(defender)
				return atk != nil && def != nil && def.Life < atk.Life
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil {
					return nil
				}
				ctx := effects.NewContext(g, item)
				if err := g.ChangePlayerLifeForEffect(ctx.Source(), item.Trigger.Event.Actor, -3); err != nil {
					return err
				}
				return effects.Proliferate{}.Apply(ctx)
			},
		}),
	})
}
