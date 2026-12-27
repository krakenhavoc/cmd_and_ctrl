package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const kylemAllStarGold = "kylem-all-star/gold"

// Kylem All-Star — Creature — Human Warrior {3}{W}, 2/2 (Unknown Event
// playtest, gap7 f061, #6479):
//
//	"When Kylem All-Star enters the battlefield, create a token copy of All
//	 that Glitters and attach it to this creature. (It's an aura with
//	 "enchanted creature gets +1/+1 for each artifact and/or enchantment you
//	 control.)
//	 Enchantments you control are Gold artifacts in addition to their other
//	 types and have "Sacrifice this artifact: Add one mana of any color.""
//
// The trigger is Domesticated Mammoth's token copy of an Aura, attached to
// the creature that made it (a Kylem that has left makes none). The static is
// two layers: a layer-4 add of the Artifact type and the Gold subtype to every
// enchantment its controller controls, the token Aura included, and a layer-6
// grant of Gold's sacrifice-for-mana ability to the same permanents (ADR 0093).
// The enchantments stay enchantments, so the Aura still counts itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c7cef71e-731b-409c-8c2a-5777e00cbf5d",
		Name:         "Kylem All-Star",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Kylem All-Star — create a token copy of All That Glitters and attach it to this creature",
				effects.F061AttachAllThatGlittersTokenToSource),
		},
		Grants: []effects.AbilityGrant{{
			Key:  kylemAllStarGold,
			Mana: []effects.ManaAbility{{Cost: effects.ManaAbilityCost{Sacrifice: true}, Produced: "{W|U|B|R|G}", Label: "Sacrifice: Add one mana of any color"}},
			Text: "Sacrifice this artifact: Add one mana of any color.",
		}},
		Static: []game.StaticAbility{
			{
				Label:     "Enchantments you control are Gold artifacts in addition to their other types and have \"Sacrifice this artifact: Add one mana of any color.\"",
				Layer:     game.Layer4Type,
				AppliesTo: effects.F061EnchantmentsYouControl,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					if !effects.HasFold(c.Types, "Artifact") {
						c.Types = append(c.Types, "Artifact")
					}
					if !effects.HasFold(c.Subtypes, "Gold") {
						c.Subtypes = append(c.Subtypes, "Gold")
					}
				},
			},
			effects.Labelled(effects.ContinuesFromEarlierLayer(effects.GrantAbilities(effects.F061EnchantmentsYouControl, kylemAllStarGold)),
				"Enchantments you control have \"Sacrifice this artifact: Add one mana of any color.\""),
		},
	})
}
