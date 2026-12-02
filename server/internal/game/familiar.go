package game

import "strings"

// familiar.go — "familiars" (Chea, Friend to Maybe Too Many, a Mystery
// Booster 2 playtest card; S82 #5465): "Bats, Birds, Cats, Dragons,
// Faeries, Foxes, Frogs, Imps, Lizards, and Spiders are familiars, as well
// as any creature with 'Familiar' in its name."

// FamiliarCreatureTypes are the ten creature types that make an object a
// familiar.
var FamiliarCreatureTypes = [...]string{"Bat", "Bird", "Cat", "Dragon", "Faerie", "Fox", "Frog", "Imp", "Lizard", "Spider"}

// IsFamiliar reports whether c is a familiar: it has one of the ten
// creature types (read through the layered view, so a changeling is one),
// or it is a creature with "Familiar" in its name.
func IsFamiliar(c *Card) bool {
	if c == nil {
		return false
	}
	for _, t := range CreatureTypesOf(c) {
		for _, f := range FamiliarCreatureTypes {
			if t == f {
				return true
			}
		}
	}
	return c.IsCreature() && strings.Contains(c.Name, "Familiar")
}
