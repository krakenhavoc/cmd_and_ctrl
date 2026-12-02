package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const writOfPassageForecast = "Forecast — {1}{U}, Reveal this card from your hand: Target creature with power 2 or less can't be blocked this turn."

// Writ of Passage — Enchantment — Aura {U} (Dissension, S82 gap batch d076, #5598):
//
//	"Enchant creature
//	 Whenever enchanted creature attacks, if its power is 2 or less, it can't be
//	 blocked this turn.
//	 Forecast — {1}{U}, Reveal this card from your hand: Target creature with
//	 power 2 or less can't be blocked this turn. (Activate only during your upkeep
//	 and only once each turn.)"
//
// The trigger belongs to the Aura (WheneverEnchantedCreatureAttacks) and its "if"
// is intervening (CR 603.4): the attacking creature's power through the layers is
// read as it attacks and again as the trigger resolves, so a creature pumped
// above 2 in response is not made unblockable. The restriction is Sneaking
// Guide's, until end of turn (CR 509.1b). Forecast (CR 702.57a) works from the
// hand (Piercing Rays's shape), its target's power a targeting restriction
// judged as it is chosen and as the ability resolves.
//
// No simplification.
func init() {
	const label = "Writ of Passage — it can't be blocked this turn"
	attacker := func(ctx *effects.Context) (game.PermanentInfo, bool) { return ctx.TriggeringPermanent() }
	trigger := effects.WheneverEnchantedCreatureAttacks(label, func(g *game.Game, item *game.StackItem) error {
		if item.Trigger == nil {
			return nil
		}
		return effects.RestrictUntilEOT{Target: item.Trigger.Event.CardID, Restrictions: game.CantBeBlocked, Label: label}.Apply(effects.NewContext(g, item))
	})
	// The "if" is checked as the creature attacks too (CR 603.4): with its power
	// above 2 then, the ability never triggers.
	attacks := trigger.AppliesTo
	trigger.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		if !attacks(ev, source, lki, g) {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && c.PowerForComparison() <= 2
	}
	effects.Register(effects.Spec{
		OracleID:     "1ea7f839-e3b8-4aff-b850-c0a98b06ae14",
		Name:         "Writ of Passage",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Triggered: []game.TriggeredAbility{effects.InterveningIf(effects.CondBoard{Name: "its power is 2 or less", Test: func(ctx *effects.Context) bool {
			info, ok := attacker(ctx)
			return ok && info.Power <= 2
		}}, trigger)},
		Activated: []effects.ActivatedAbility{{
			Label:     writOfPassageForecast,
			Purpose:   effects.ForTargets(effects.CantBeBlockedUntilEOT(0, 0, 0)),
			Zones:     []game.ZoneKind{game.ZoneHand},
			Cost:      effects.Plus(effects.ManaCost("{1}{U}"), game.AbilityCost{RevealThis: true}),
			Targets:   effects.TargetCreature("target creature with power 2 or less", effects.PowerLE(2)),
			Condition: effects.AllConditions(effects.DuringYourUpkeep(), effects.OncePerTurnActivation(writOfPassageForecast)),
			Effect:    effects.OldB095TargetCantBeBlocked(label),
		}},
	})
}
