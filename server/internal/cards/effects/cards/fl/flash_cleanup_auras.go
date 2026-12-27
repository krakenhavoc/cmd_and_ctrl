package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// flash_cleanup_auras.go — the Visions-era commons and uncommons that
// print the same rider as Necromancy (#3712, on #3156):
//
//	"You may cast this spell as though it had flash. If you cast it any
//	 time a sorcery couldn't have been cast, the controller of the
//	 permanent it becomes sacrifices it at the beginning of the next
//	 cleanup step."
//
// Each sets Spec.FlashWithCleanupSacrifice (game/flash_cleanup_sacrifice.go)
// and otherwise reads like any other Aura of its kind:
//
//	Lightning Reflexes {1}{R}  Enchanted creature gets +1/+0 and has first strike.
//	Spider Climb       {G}     Enchanted creature gets +0/+3 and has reach.
//	Soar               {1}{U}  Enchanted creature gets +0/+1 and has flying.
//	Armor of Thorns    {1}{G}  Enchant nonblack creature; gets +2/+2.
//	Grave Servitude    {1}{B}  Enchanted creature gets +3/-1 and is black.
//	Mystic Veil        {1}{U}  Enchanted creature has shroud.
//	Relic Ward         {1}{W}  Enchant artifact; it has shroud.
//	Ward of Lights     {W}{W}  As this Aura enters, choose a color; protection from it
//	                           that doesn't remove this Aura (CR 702.16n).
//	Parapet            {1}{W}  Creatures you control get +0/+1 (not an Aura).
//
// Shroud and protection are the engine's own keywords and tokens, so
// the targeting and damage gates read them with no card-side code.
// No simplification.
func init() {
	aura := func(oracleID, name string, target *game.TargetSpec, statics ...game.StaticAbility) effects.Spec {
		return effects.Spec{
			OracleID:                  oracleID,
			Name:                      name,
			Completeness:              effects.CompletenessFull,
			FlashWithCleanupSacrifice: true,
			Targets:                   target,
			Purpose:                   game.Purpose{Aura: game.AuraBenefit},
			Static:                    statics,
		}
	}

	effects.Register(aura("2b0c82f1-078a-4e8b-8e43-407f5c5d8549", "Lightning Reflexes", effects.EnchantCreature(),
		effects.PumpAttached(1, 0), effects.GrantToAttached("first strike")))
	effects.Register(aura("2636aafa-83f9-4b72-b729-04e1c3aa0eec", "Spider Climb", effects.EnchantCreature(),
		effects.PumpAttached(0, 3), effects.GrantToAttached("reach")))
	effects.Register(aura("acee6f4f-8b66-495d-bb0e-71c339e7dc49", "Soar", effects.EnchantCreature(),
		effects.PumpAttached(0, 1), effects.GrantToAttached("flying")))
	effects.Register(aura("31ead5a5-aa01-4601-8d3e-267b65fce3bb", "Armor of Thorns",
		effects.TargetCreature("enchant nonblack creature", effects.NonBlack()),
		effects.PumpAttached(2, 2)))
	effects.Register(aura("6f54e7ea-bb87-4ce0-96b6-4fc82605ed2a", "Grave Servitude", effects.EnchantCreature(),
		effects.OnePrintedEffect("Enchanted creature gets +3/-1 and is black.",
			effects.PumpAttached(3, -1), effects.SetAttachedColors("B"))...))
	effects.Register(aura("43c88fcd-aac9-4741-8fd6-31ac81c5bb6f", "Mystic Veil", effects.EnchantCreature(),
		effects.GrantToAttached("shroud")))
	effects.Register(aura("c6321de2-80b0-4679-93cf-97df75344e97", "Relic Ward",
		effects.TargetPermanent("enchant artifact", effects.Artifact()),
		effects.GrantToAttached("shroud")))

	// CR 702.16n: "This effect doesn't remove Ward of Lights." (#4843)
	ward := aura("edc05b33-2bfa-4692-bb3b-26b7cf111ce8", "Ward of Lights", effects.EnchantCreature(),
		effects.ProtectionFromChosenColorSparingThisAura())
	ward.AsEnters = effects.ChooseColorAsEnters(game.ColorForProtection, "Ward of Lights")
	effects.Register(ward)

	effects.Register(effects.Spec{
		OracleID:                  "4e73634a-9df8-4c36-b1d2-f366eae902fc",
		Name:                      "Parapet",
		Completeness:              effects.CompletenessFull,
		FlashWithCleanupSacrifice: true,
		Static: []game.StaticAbility{{
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			Label:    "Creatures you control get +0/+1.",
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.Controller == source.Controller
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Toughness++
			},
		}},
	})
}
