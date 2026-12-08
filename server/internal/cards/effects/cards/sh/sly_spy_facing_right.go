package cardssh

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// Sly Spy — Creature — Human Spy {2}{B}, 2/2 (Unstable, the "facing right"
// printing; S82 GAP9 h042, owner answer Q25 (b), #6479):
//
//	"Whenever this creature deals combat damage to a player, you may destroy
//	 target creature facing right in its art. (Creatures without faces don't
//	 face anywhere.)"
//
// "Facing right" is the Scryfall Tagger slug facing-right on the target's
// art (effects.SlySpy); a token is judged by the art it is drawn with, and
// one with no printed art faces nowhere.
//
// No simplification.
func init() {
	effects.Register(effects.SlySpy("8ca76d15-a3b8-424e-920a-66d28da6ef62", "right"))
}
