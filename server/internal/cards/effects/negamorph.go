package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// Negamorph is "Negamorph <cost>" (Flavor Disaster, a Mystery Booster 2
// playtest card, #5465): "You may cast this card face down as a 2/2
// creature for {3}. Turn it face up any time for its negamorph cost and
// put a -1/-1 counter on it." Megamorph (CR 702.37b) with a -1/-1 counter
// in place of the +1/+1 one, riding the cost the same way: an effect that
// turns the permanent face up puts no counter on it.
func Negamorph(cost string) game.AlternativeCost {
	ac := faceDownCast("negamorph", "Negamorph", game.FaceDownMorphed, cost, false)
	ac.FaceDown.FaceUpMinusCounter = true
	return ac
}
