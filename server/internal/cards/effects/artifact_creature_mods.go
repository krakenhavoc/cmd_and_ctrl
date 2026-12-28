package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// ArtifactCreatureMods is "becomes an artifact creature" and "becomes a
// <creature types> artifact creature" (layer 4) with no "in addition". CR
// 205.1b: both "allow the object to retain all of its prior card types and
// subtypes", and the second replaces its creature types with the ones named.
// So an enchantment creature stays an enchantment and an artifact land stays a
// land, while a Golem that becomes an Angel artifact creature is no longer a
// Golem.
//
// It is not game.SetTypesMod, which is "becomes a Treasure artifact" (CR
// 205.1a) and takes the other card types away. A card that says "in addition to
// its other types" keeps its creature types too: game.AddSubtypesMod.
func ArtifactCreatureMods(creatureTypes ...string) []game.Mod {
	mods := []game.Mod{game.AddTypesMod("Artifact", "Creature")}
	if len(creatureTypes) > 0 {
		mods = append(mods, game.SetCreatureTypesMod(creatureTypes...))
	}
	return mods
}
