package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Sphere — Plane — Las Vegas (Unknown Event, S82 #6479):
//
//	"Whenever a creature you control becomes blocked, round both its power and
//	 toughness up to the nearest 5. (A creature with 5 power would round up to
//	 5.)
//	 Whenever Chaos ensues, Amass Fans 5. (Put five +1/+1 counters on an Army
//	 you control. It's also a Fan. If you don't control an army, create a 0/0
//	 red Fan Army creature token first.)"
//
// A plane (ADR 0216 §6). The rounding is a one-shot instruction with no stated
// duration, so it lasts until the end of the game (CR 611.2a) and, being a
// change to one object, ends if that object becomes another (CR 400.7): a
// layer-7c +P/+T pinned to the creature, sized as the ability resolves so its
// current power and toughness are exactly the rounded ones, and counters or
// effects that come later still apply on top. The event is one per blocked
// attacker however many creatures block it (CR 506.4). The amass is the
// keyword action with its token printed red (the Fan Army), not the black Army
// the keyword makes by default.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bc7a3c30-79af-4c60-83b7-8b1984a12e61",
		Name:         "The Sphere",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Amass: 5},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBecomesBlocked,
				func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					c, ok := g.LookupCardForEffect(ev.CardID)
					return ok && c.Controller == source.Controller
				},
				"The Sphere — round its power and toughness up to the nearest 5",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					id := item.Trigger.Event.CardID
					g.RecomputeLayersIfStaleLocked()
					c, ok := g.LookupCardForEffect(id)
					if !ok || !effects.OnBattlefield(g, id) {
						return nil
					}
					dp := theSphereRoundUp5(c.CurrentPower()) - c.CurrentPower()
					dt := theSphereRoundUp5(c.CurrentToughness()) - c.CurrentToughness()
					if dp == 0 && dt == 0 {
						return nil
					}
					return effects.ScopedEffectFor{
						Target:   id,
						Mods:     []game.Mod{game.ModifyPTMod(dp, dt)},
						Duration: g.PinnedTo(game.IndefiniteDuration(), id),
						Label:    "The Sphere — power and toughness rounded up to the nearest 5",
					}.Apply(effects.NewContext(g, item))
				}),
			effects.WheneverChaosEnsues("The Sphere — amass Fans 5",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					fanArmy := game.Card{
						Name:           "Fan " + game.ArmySubtype,
						TypeLine:       "Token Creature — Fan " + game.ArmySubtype,
						Colors:         []string{"R"},
						PrintedPTKnown: true,
					}
					return g.AmassKeyedForEffect(item.Controller, ctx.Source(), fanArmy, ctx.TextSubtype("Fan"), 5, game.KeyedTail{})
				}),
		},
	})
}

// theSphereRoundUp5 rounds n up to the nearest multiple of 5: 5 stays 5, 6
// becomes 10, 0 stays 0 and -3 becomes 0.
func theSphereRoundUp5(n int) int {
	q := n / 5
	if n > 0 && n%5 != 0 {
		q++
	}
	return q * 5
}
