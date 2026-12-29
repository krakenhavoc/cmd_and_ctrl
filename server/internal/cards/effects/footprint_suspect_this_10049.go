package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// footprint_suspect_this_10049.go — "suspect it" on the item's own source
// as a Do step that declares its footprint (#10049, trig156), so an entry
// that suspects itself (Person of Interest, Barbed Servitor, Frantic
// Scapegoat) no longer asks beside every other trigger in its batch.

// SuspectThis is "suspect it" (CR 701.60a) for the item's source, if it is
// still on the battlefield and still the object that triggered (CR 400.7).
// It does what Suspect{Target: the source} does.
//
// Its footprint is game.FootprintKeywordOnSource, the access
// ThisKeywordsUntilEOT declares: suspecting writes the source alone (its
// designation, and the menace and can't-block it carries through the
// layers, CR 701.60c) and emits no event. Anything that reads or writes
// the source ties with it, and a static reading characteristics sees the
// write.
type SuspectThis struct{}

func (SuspectThis) Apply(ctx *Context) error {
	if ctx == nil || ctx.Item == nil {
		return nil
	}
	if !OnBattlefield(ctx.Game, ctx.Item.SourceCardID) || SourceIsNewObject(ctx.Game, ctx.Item) {
		return nil
	}
	return Suspect{Target: ctx.Item.SourceCardID}.Apply(ctx)
}

func (SuspectThis) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintKeywordOnSource}, true
}
