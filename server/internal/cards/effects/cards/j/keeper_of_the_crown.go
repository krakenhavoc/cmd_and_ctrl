package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const (
	keeperOfTheCrownOracle = "8ba8b599-f724-4845-9169-81adf2aa6142"
	keeperOfTheCrownMana   = "keeper-of-the-crown/coronation-any-color"
)

// Keeper of the Crown // Coronation of the Wilds — Creature — Human Noble
// {2}{L}, 3/4 // Sorcery — Adventure {2}{G} (Mystery Booster 2 playtest):
//
//	"({L} can be paid with one mana from a legendary source.)
//	 Other legendary creatures you control get +1/+1 and have
//	 indestructible."
//	// "Target creature you control becomes a legendary Noble in addition
//	 to its other types and gains "{T}: Add one mana of any color."
//	 Draw a card."
//
// {L} is a mana symbol the cost parser reads as a slot paid only by mana
// a legendary source made (game.ColorRequirement.Legendary, the
// ManaSourceLegendary bit snapshotted at mint), as {S} is paid by a snow
// source. The adventure's effect has no duration, so it lasts as long as
// the creature does: a layer-4 supertype and subtype addition and a
// layer-6 grant of the mana ability, in one indefinite scoped effect.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     keeperOfTheCrownOracle,
		Name:         "Keeper of the Crown",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: keeperOfTheCrownMana,
			Mana: []effects.ManaAbility{{
				Cost:     effects.ManaAbilityCost{Tap: true},
				Produced: "{W|U|B|R|G}",
				Label:    "Add one mana of any color",
			}},
			Text: "{T}: Add one mana of any color.",
		}},
		Static: []game.StaticAbility{
			effects.B16Anthem(effects.OtherLegendaryCreaturesYouControl, 1, 1),
			effects.KeywordGrant(effects.OtherLegendaryCreaturesYouControl, "indestructible"),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     keeperOfTheCrownOracle + "#1",
		Name:         "Coronation of the Wilds",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature you control", effects.YouControl()),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				for _, t := range ctx.LegalTargets() {
					return effects.ScopedEffectFor{
						Target: t.ID,
						Mods: []game.Mod{
							game.AddSupertypesMod("Legendary"),
							game.AddSubtypesMod(ctx.TextSubtype("Noble")),
							game.GrantAbilitiesMod(keeperOfTheCrownMana),
						},
						Duration: game.IndefiniteDuration(),
						Label:    "Coronation of the Wilds — a legendary Noble with {T}: Add one mana of any color",
					}.Apply(ctx)
				}
				return nil
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				return effects.DrawCards{N: 1}.Apply(ctx)
			}),
		),
	})
}
