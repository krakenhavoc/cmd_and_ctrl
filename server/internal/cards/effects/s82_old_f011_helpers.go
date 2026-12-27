package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f011_helpers.go — shared bodies for gap7 batch f011 (#6479, S82).

// EachCreatureGetsPerOtherSharingAType is "Each creature gets +1/+1 for each
// other creature on the battlefield that shares at least one creature type
// with it" (Coat of Arms, Velis Vel): a layer-7c modification read for each
// creature as it is, through the layered types (a changeling shares with
// everything).
func EachCreatureGetsPerOtherSharingAType() game.StaticAbility {
	return game.StaticAbility{
		Label:    "Each creature gets +1/+1 for each other creature that shares a creature type with it.",
		Layer:    game.Layer7PT,
		SubLayer: game.SubLayer7C_Modify,
		AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
			return target.IsCreature()
		},
		Apply: func(c *game.Characteristic, target *game.Card, g *game.Game, source *game.Card) {
			n := sharedCreatureTypeCount(g, target, source)
			c.Power += n
			c.Toughness += n
		},
	}
}

// sharedCreatureTypeCount is the count for `target`: the other creatures
// that share a creature type with it, among those the static's controller
// sees. At an Emperor table that is the creatures within the controller's
// range of influence, even when it boosts a creature whose own range is
// smaller (CR 801.11 and both its Coat of Arms examples, #9148).
func sharedCreatureTypeCount(g *game.Game, target, source *game.Card) int {
	if g == nil || g.Battlefield == nil {
		return 0
	}
	viewer := uuid.Nil
	if source != nil {
		viewer = source.Controller
	}
	n := 0
	for i := range g.Battlefield.Cards {
		other := &g.Battlefield.Cards[i]
		if other.InstanceID == target.InstanceID || !other.IsCreature() || !g.SeesForEffect(viewer, other) {
			continue
		}
		if game.SharesCreatureType(target, other) {
			n++
		}
	}
	return n
}

// AllSpellsHave is "<these> spells have <keywords>" for EVERY player's
// spells (Trail of the Mage-Rings's "Instant and sorcery spells have
// rebound"): SpellsYouControlHave without the controller test, a static over
// the spells on the stack. `spell` narrows which spells; nil is every spell.
func AllSpellsHave(spell CardPredicate, keywords ...string) game.StaticAbility {
	return game.StaticAbility{
		Label:         "Certain spells have " + joinWords(keywords) + ".",
		Layer:         game.Layer6Ability,
		AffectsSpells: true,
		AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
			return spell == nil || spell(g, source.Controller, game.ThroughTextOf(source, *target))
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			for _, kw := range keywords {
				c.Abilities = game.AppendKeywordAbility(c.Abilities, kw)
			}
		},
	}
}
