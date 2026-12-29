package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// footprint_artifact_pump_9883.go — #9883: Pyreswipe Hawk's attack trigger
// as a declared step, so a batch it sits in with items that change none of
// its controller's artifacts no longer asks for an order.

// ThisGetsGreatestArtifactManaValueUntilEOT is "this creature gets +X/+0
// until end of turn, where X is the greatest mana value among artifacts you
// control" (Pyreswipe Hawk). X is read as the item resolves; at 0 nothing
// happens.
//
// Its footprint is a read of its controller's artifacts
// (game.FootprintCondArtifacts), then a pump of the item's source
// (game.FootprintPumpSource). +X/+0 never lowers toughness.
type ThisGetsGreatestArtifactManaValueUntilEOT struct{ Label string }

func (s ThisGetsGreatestArtifactManaValueUntilEOT) Apply(ctx *Context) error {
	if ctx == nil || ctx.Item == nil {
		return nil
	}
	x := Cmdr2S18GreatestArtifactManaValue(ctx.Game, ctx.Controller())
	if x <= 0 {
		return nil
	}
	return BoostUntilEOT{Target: ctx.Item.SourceCardID, Power: x, Label: s.Label}.Apply(ctx)
}

func (s ThisGetsGreatestArtifactManaValueUntilEOT) footprints() ([]game.FootprintStep, bool) {
	return []game.FootprintStep{
		CondStep(game.FootprintCondArtifacts, 0),
		{Kind: game.FootprintPumpSource},
	}, true
}
