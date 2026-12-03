package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Strixhaven Film Student // Cut — {4}{R} Creature — Human Advisor 4/3 //
// {1}{R} Sorcery (Unknown Event, S82 gap7 f070, #6479):
//
//	"Whenever a legendary creature you control deals combat damage to a
//	 player, Strixhaven Film Student becomes prepared."
//	 Cut: "Cut deals 4 damage to target creature."
//
// Abigale, Poet Laureate's shape: a prepare-layout card is two registered
// rows (the creature, and "#1" for the prepare spell), and BecomePrepared
// is the ability's whole effect. The trigger is Vraska Joins Up's
// legendary-creature combat-damage condition.
//
// No simplification.
func init() {
	const oracle = "c5fc0e43-fb1a-40f1-b476-ac0caa54f23b"
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Strixhaven Film Student",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B24LegendaryCreatureYouControlDealtCombatDamageToPlayer(ev, source, g)
			}, "Strixhaven Film Student — becomes prepared", func(g *game.Game, item *game.StackItem) error {
				return effects.BecomePrepared{Target: item.SourceCardID}.Apply(effects.NewContext(g, item))
			}),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#1",
		Name:         "Cut",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.ForTargets(effects.DamageToTarget(0, 4)),
		OnResolve:    effects.DamageToFirstTargetStep(4),
	})
}
