package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stinkdrinker Bandit — Creature — Goblin Rogue {3}{B}, 2/1 (#5592):
//
//	"Prowl {1}{B}
//	Whenever a Rogue you control attacks and isn't blocked, it gets +2/+1
//	until end of turn."
//
// Prowl is the gated alternative cost. The trigger watches
// game.EventAttacksUnblocked, one per creature a defending player's
// completed block declaration left unblocked (CR 509.3g), so it triggers
// once for each Rogue its controller controls that is attacking and
// unblocked as blockers are declared; a Rogue put onto the battlefield
// attacking afterwards (ninjutsu) is never named. "It" is that Rogue as the
// trigger resolves: one that has left the battlefield gets nothing.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "dadae60e-b91e-435f-85e0-518dfa419530",
		Name:             "Stinkdrinker Bandit",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Prowl("{1}{B}")},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttacksUnblocked, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventAttacksUnblocked {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.Controller == source.Controller && c.IsCreature() && c.HasSubtype(source.TextSubtype("Rogue"))
			}, "Stinkdrinker Bandit — the unblocked Rogue gets +2/+1 until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					info, ok := ctx.TriggeringPermanent()
					if item.Trigger == nil || !ok || info.Left {
						return nil
					}
					return effects.BoostUntilEOT{Target: item.Trigger.Event.CardID, Power: 2, Toughness: 1,
						Label: "Stinkdrinker Bandit — +2/+1"}.Apply(ctx)
				}),
		},
	})
}
