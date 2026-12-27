package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// footprint_keyword_on_source_8724.go — "this creature gains <keyword>
// until end of turn" and "loses <keyword>" as a Do step that declares its
// footprint (#8724, ADR 0018's hundred-and-second amendment), so a landfall
// self-grant (Snapping Creeper, Fledgling Griffin, Shoal Serpent) no
// longer asks beside every other trigger in its batch.

// ThisKeywordsUntilEOT is "this creature gains <Keywords> until end of
// turn", or with Lose "loses <Keywords> until end of turn": a layer-6
// record pinned to the item's source (CR 613.1f), if the source is still
// on the battlefield and still the object that triggered (CR 400.7). It does what ThisGainsKeywordUntilEndOfTurn and
// ThisLosesKeywordUntilEndOfTurn do.
//
// Its footprint is game.FootprintKeywordOnSource: a write of the source
// alone, and registering the record emits no event.
type ThisKeywordsUntilEOT struct {
	Keywords []string
	Lose     bool
	Label    string
}

func (s ThisKeywordsUntilEOT) Apply(ctx *Context) error {
	if ctx == nil || ctx.Item == nil || len(s.Keywords) == 0 {
		return nil
	}
	src := ctx.Item.SourceCardID
	if !OnBattlefield(ctx.Game, src) || SourceIsNewObject(ctx.Game, ctx.Item) {
		return nil
	}
	mod := game.AddKeywordsMod(s.Keywords...)
	if s.Lose {
		mod = game.RemoveKeywordsMod(s.Keywords...)
	}
	return UntilEndOfTurn(ctx, src, nil, s.Label, mod)
}

func (s ThisKeywordsUntilEOT) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintKeywordOnSource}, len(s.Keywords) > 0 && s.Label != ""
}
