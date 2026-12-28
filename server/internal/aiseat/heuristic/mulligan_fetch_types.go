package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mulligan_fetch_types.go is Config.KeepReadsFetchTypes (#9935): the
// opening-hand checks read a land with no mana ability on the view as
// any colour, which is right for Prismatic Vista or Fabled Passage ("a
// basic land card") and wrong for a fetch that names its land types.
// Seed 305000 seat 3 (The Ur-Dragon) kept Plains, Polluted Delta and
// Birds of Paradise {G} out of mulligans: Polluted Delta finds an Island
// or a Swamp, so the hand had no green source, and the seat cast nothing
// on its own turns 3–6.

// handLandColours is the colours an opening-hand land is read for, and
// whether it is read as any colour. A land's mana abilities name its
// colours (producedColors); a colourless-only land makes none. A land
// with neither is any colour, unless fetches is on and its land-search
// rows all name basic land types: then it is those types' colours.
func handLandColours(c *protocol.CardView, fetches bool) (colors map[string]bool, wild bool) {
	colors = producedColors(c)
	if len(colors) > 0 || colorlessOnly(c) {
		return colors, false
	}
	if fetches {
		if named := namedFetchColours(c); len(named) > 0 {
			return named, false
		}
	}
	return colors, true
}

// basicTypeColour is each basic land type and the colour its intrinsic
// mana ability makes.
var basicTypeColour = map[string]string{"plains": "W", "island": "U", "swamp": "B", "mountain": "R", "forest": "G"}

// namedFetchColours is the colours of the basic land types c's
// land-search rows name (fetchColours' reading, #9935). It is empty when
// c has no such row or when any of them names no type, as Prismatic
// Vista's "basic land card" does: that row finds any colour.
func namedFetchColours(c *protocol.CardView) map[string]bool {
	out := map[string]bool{}
	for i := range c.AbilityRows {
		row := &c.AbilityRows[i]
		if row.Purpose == nil || row.Purpose.Lands <= 0 {
			continue
		}
		l := strings.ToLower(row.Label)
		named := false
		for t, col := range basicTypeColour {
			if strings.Contains(l, t) {
				out[col], named = true, true
			}
		}
		if !named {
			return nil
		}
	}
	return out
}
