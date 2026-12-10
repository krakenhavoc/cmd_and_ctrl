package cardssh

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// Sly Spy — Creature — Human Spy {2}{B}, 2/2 (Unstable, the "facing left"
// printing; S82 GAP9 h042, owner answer Q25 (b), #6479):
//
//	"Whenever this creature deals combat damage to a player, you may destroy
//	 target creature facing left in its art. (Creatures without faces don't
//	 face anywhere.)"
//
// "Facing left" is the Scryfall Tagger slug facing-left on the target's
// art (effects.SlySpy); a token is judged by the art it is drawn with, and
// one with no printed art faces nowhere.
//
// No simplification.
func init() {
	effects.Register(effects.SlySpy("25aa7281-faf7-44a0-8969-112f40419796", "left"))
}
