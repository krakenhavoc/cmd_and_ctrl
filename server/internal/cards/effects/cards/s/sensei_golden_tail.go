package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const senseiGoldenTailGrant = "sensei-golden-tail/bushido"

// Sensei Golden-Tail — Legendary Creature — Fox Samurai {1}{W}, 2/1 (Champions
// of Kamigawa, #5603):
//
//	"Bushido 1
//	 {1}{W}, {T}: Put a training counter on target creature. That creature
//	 gains bushido 1 and becomes a Samurai in addition to its other creature
//	 types. Activate only as a sorcery."
//
// The counter is a plain named counter. The gain and the type are one
// duration-less effect (CR 611.2a) pinned to the creature as it is now: a
// bundle that carries the Bushido trigger and a layer-4 subtype.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "63305fd4-068f-498b-a01e-0b375c592797",
		Name:         "Sensei Golden-Tail",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.Bushido(1, "Sensei Golden-Tail")},
		Grants: []effects.AbilityGrant{{
			Key:       senseiGoldenTailGrant,
			Triggered: []game.TriggeredAbility{effects.Bushido(1, "Bushido 1")},
			Text:      "Bushido 1",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:        "{1}{W}, {T}: Put a training counter on target creature. That creature gains bushido 1 and becomes a Samurai in addition to its other creature types. Activate only as a sorcery.",
			Cost:         effects.Plus(effects.ManaCost("{1}{W}"), effects.TapCost()),
			SorcerySpeed: true,
			Targets:      effects.TargetCreature("target creature"),
			// #7635: bushido helps the creature that gets it.
			Purpose: game.Purpose{Targets: game.ForTargets(game.TargetPurpose{Slot: 0, Lasting: game.TargetBenefit})},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind != game.TargetCard || !effects.OnBattlefield(g, t.ID) {
						continue
					}
					if err := (effects.AddCounter{Target: t.ID, Kind: "training", N: 1}).Apply(ctx); err != nil {
						return err
					}
					return effects.GrantAbilitiesFor{
						Target:   t.ID,
						Keys:     []string{senseiGoldenTailGrant},
						Also:     []game.Mod{game.AddSubtypesMod(ctx.TextSubtype("Samurai"))},
						Duration: g.PinnedTo(game.IndefiniteDuration(), t.ID),
						Label:    "Sensei Golden-Tail — gains bushido 1 and becomes a Samurai",
					}.Apply(ctx)
				}
				return nil
			},
		}},
	})
}
