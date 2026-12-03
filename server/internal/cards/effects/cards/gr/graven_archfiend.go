package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Graven Archfiend — Artifact Creature — Gargoyle Demon {3}{B}{B}, 4/5
// (Alchemy):
//
//	"As an additional cost to cast this spell, you may sacrifice a non-Demon
//	 creature.
//	 Flying
//	 When Graven Archfiend enters, if its additional cost was paid, conjure a
//	 card named Demonic Pact onto the battlefield."
//
// A plain optional additional cost (Voltage Surge's shape, no kicker), read
// back from the record the entering permanent carries (CR 400.7d), as an
// intervening "if" (CR 603.4). Demonic Pact is a real conjured card (ADR 0099
// amendment 2026-11-24).
//
// No simplification.
func init() {
	enters := effects.WhenThisEnters("Graven Archfiend — if its additional cost was paid, conjure a card named Demonic Pact onto the battlefield",
		effects.Do(effects.CheckConjure("Graven Archfiend",
			effects.Conjure{Names: []string{"Demonic Pact"}, Zone: game.ZoneBattlefield})))
	when := enters.AppliesTo
	enters.AppliesTo = func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
		return (when == nil || when(ev, source, ch, g)) && source != nil &&
			game.OptionalCostTimesPaid(*source, source.Provenance.OptionalCosts, effects.OptionalAdditionalCostKey) > 0
	}
	effects.Register(effects.Spec{
		OracleID:        "ba3f0051-ccd9-4b45-a1de-76c982935cbd",
		Name:            "Graven Archfiend",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		OptionalCosts: []game.AdditionalCost{{
			Optional:  true,
			Key:       effects.OptionalAdditionalCostKey,
			Sacrifice: effects.SacrificeSpec("a non-Demon creature", effects.Creature(), effects.Not(effects.HasSubtype("Demon"))),
			Label:     "Sacrifice a non-Demon creature",
		}},
		Triggered: []game.TriggeredAbility{enters},
	})
}
