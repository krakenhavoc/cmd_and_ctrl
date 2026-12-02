package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const (
	hishDaunt     = "hish-of-the-snake-cult/daunt"
	hishPoisonous = "hish-of-the-snake-cult/poisonous-2"
)

// Hish of the Snake Cult — Legendary Creature — Snake {2}{B}{G}{U}, 2/5
// (Mystery Booster 2 playtest):
//
//	"Nagas and Serpents you control are Snakes. (We'll errata this to be true.)
//	 Snakes you control have daunt, deathtouch, and poisonous 2. (A creature with
//	 daunt can't be blocked by creatures with power 2 or less. Whenever a creature
//	 with poisonous 2 deals combat damage to a player, that player gets two poison
//	 counters.)"
//
// The first sentence is a layer-4 type change (CR 613.1d) on every
// permanent you control with the Naga or Serpent subtype, so the second
// sentence, read after it, sees them as Snakes. Daunt is the reminder
// text's block restriction (CR 509.1b), granted as an ability bundle
// that carries the rule (ADR 0093), so a Snake that loses its abilities
// loses daunt; deathtouch is a keyword grant (layer 6); poisonous 2 is
// the CR 702.70a trigger, granted as Virulent Sliver grants poisonous 1.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0f15dd1b-3d32-4d58-ba46-957f108ae677",
		Name:         "Hish of the Snake Cult",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{
			{
				Key: hishDaunt,
				BlockRules: []game.BlockRule{
					effects.CantBeBlockedBy(effects.OnSelf(), effects.PowerLE(2), "creatures with power 2 or less"),
				},
				Text: "Daunt (This creature can't be blocked by creatures with power 2 or less.)",
			},
			{
				Key: hishPoisonous,
				Triggered: []game.TriggeredAbility{
					effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToAPlayer,
						"Poisonous 2 — that player gets two poison counters",
						func(g *game.Game, item *game.StackItem) error {
							victim := item.Trigger.Event.Target
							if g.PlayerByIDForEffect(victim) == nil {
								return nil
							}
							return g.AddPlayerCounterByForEffect(item.Controller, victim, game.CounterPoison, 2)
						}),
				},
				Text: "Poisonous 2 (Whenever this creature deals combat damage to a player, that player gets two poison counters.)",
			},
		},
		Static: []game.StaticAbility{
			{
				Label: "Nagas and Serpents you control are Snakes.",
				Layer: game.Layer4Type,
				AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
					return target.Controller == source.Controller &&
						(target.HasSubtype(source.TextSubtype("Naga")) || target.HasSubtype(source.TextSubtype("Serpent")))
				},
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					if snake := source.TextSubtype("Snake"); !effects.HasFold(c.Subtypes, snake) {
						c.Subtypes = append(c.Subtypes, snake)
					}
				},
			},
			effects.TribalKeywordGrant(hishSnakes, "deathtouch"),
			effects.TribalAbilityGrant(hishSnakes, hishDaunt, hishPoisonous),
		},
	})
}

var hishSnakes = effects.TribeFilter{Tribes: []string{"Snake"}, YoursOnly: true}
