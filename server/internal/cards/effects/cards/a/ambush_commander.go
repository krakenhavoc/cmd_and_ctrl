package cardsa

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ambush Commander — Creature — Elf {3}{G}{G}, 2/2 (Scourge, S82 older-set gap
// d025, #5608):
//
//	"Forests you control are 1/1 green Elf creatures that are still lands.
//	 {1}{G}, Sacrifice an Elf: Target creature gets +3/+3 until end of turn."
//
// Three layers over the Forests you control, as Ashaya's do for lands: layer 4
// makes them Elf creatures (the land types stay), layer 5 makes them green and
// layer 7b sets 1/1. The sacrifice is a cost and may be a Forest it animates
// or the Commander itself.
//
// No simplification.
func init() {
	forests := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.HasCardType("land") && target.HasSubtype(source.TextSubtype("Forest")) && target.Controller == source.Controller
	}
	effects.Register(effects.Spec{
		OracleID:     "e75b2a97-b28d-43fe-8b1e-ba87a09f339c",
		Name:         "Ambush Commander",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{
				Layer:     game.Layer4Type,
				Label:     "Forests you control are 1/1 green Elf creatures that are still lands.",
				AppliesTo: forests,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					if !slices.Contains(c.Types, "Creature") {
						c.Types = append(c.Types, "Creature")
					}
					elf := source.TextSubtype("Elf")
					if !slices.Contains(c.Subtypes, elf) {
						c.Subtypes = append(c.Subtypes, elf)
					}
				},
			},
			{
				Layer:     game.Layer5Color,
				Label:     "Forests you control are green.",
				AppliesTo: forests,
				// CR 613.6: one printed effect, begun in layer 4.
				ContinuesAfterRemoval: true,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					c.Colors = []string{source.TextColor("G")}
				},
			},
			{
				Layer:     game.Layer7PT,
				SubLayer:  game.SubLayer7B_Set,
				Label:     "Forests you control are 1/1.",
				AppliesTo: forests,
				// CR 613.6: one printed effect, begun in layer 4.
				ContinuesAfterRemoval: true,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Power, c.Toughness = 1, 1
				},
			},
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{G}, Sacrifice an Elf: Target creature gets +3/+3 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump | game.AnswerSacOutlet, Targets: game.ForTargets(effects.BenefitUntilEOT(0, 3, 3))},
			Cost:    effects.Plus(effects.ManaCost("{1}{G}"), game.AbilityCost{SacrificeOther: effects.SacrificeSpec("an Elf", effects.OfCreatureType("Elf"))}),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.BoostTargetUntilEOT("Ambush Commander — +3/+3", 3, 3),
		}},
	})
}
