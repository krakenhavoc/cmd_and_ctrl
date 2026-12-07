package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_seam9_10_helpers.go — S9-10 (#6479): copy effects II, the catalog
// half. The engine half is game/copy.go and game/enter_as_copy_static.go.

// CreatureTokensYouControlEnterAsCopyOfThis is Thunderbond Vanguard's
// "Each creature token you control enters as a copy of this creature."
// (CR 614.1c, CR 707.2): Essence of the Wild's static replacement
// (#6262), narrowed to tokens. Whether the entering object is a creature
// is read as it would enter (CR 614.12).
func CreatureTokensYouControlEnterAsCopyOfThis(label string) game.ReplacementEffect {
	r := CreaturesYouControlEnterAsCopyOfThis(label)
	applies := r.AppliesTo
	r.AppliesTo = func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
		if !applies(ev, g, src) {
			return false
		}
		entering, ok := g.LookupCardForEffect(ev.CardID)
		return ok && entering.IsToken()
	}
	return r
}
