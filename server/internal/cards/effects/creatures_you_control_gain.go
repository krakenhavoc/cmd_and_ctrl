package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CreaturesYouControlGainUntilEOT is "creatures you control gain
// <keywords> until end of turn": GrantKeywordUntilEOT over the creatures
// the item's controller controls as it resolves, locked in then (CR
// 611.2c). Ten Wizards Mountain's chaos ability (#8089).
//
// GrantKeywordUntilEOT itself can't declare what it touches, because its
// Match is a closure. This one names its set, so it declares a footprint
// (game.FootprintKeywordsOnYourCreatures): it writes those creatures,
// reads which they are, and emits nothing. The check describes it only for
// the keywords nothing reads between two resolutions; "gain hexproof" or
// "gain indestructible" keeps its prompt.
type CreaturesYouControlGainUntilEOT struct {
	// Keywords are canonical lowercase tokens, as GrantKeywordUntilEOT's.
	Keywords []string
	Label    string
	// Others leaves the item's source out: "other creatures you control
	// gain ..." (Rumbleweed, #9903). The footprint is the same: it
	// declares the source keyworded too, which can only ask more.
	Others bool
}

func (s CreaturesYouControlGainUntilEOT) Apply(ctx *Context) error {
	match := And(Creature(), YouControl())
	if s.Others {
		match = And(match, OtherThan(ctx.Source()))
	}
	return GrantKeywordUntilEOT{Match: match, Keywords: s.Keywords, Label: s.Label}.Apply(ctx)
}

// Footprint: a keyword grant to the controller's creatures; a row with no
// keyword or label declares none.
func (s CreaturesYouControlGainUntilEOT) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintKeywordsOnYourCreatures, Keywords: s.Keywords}, len(s.Keywords) > 0 && s.Label != ""
}
