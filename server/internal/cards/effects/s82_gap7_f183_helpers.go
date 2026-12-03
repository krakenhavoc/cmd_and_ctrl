package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_gap7_f183_helpers.go — shared by S82 GAP7 batch f183 (#6479).

// PerpetualKeywordOnDuplicates registers the keyed "then" of a duplicate
// conjure whose text goes on "The duplicate perpetually gains <keyword>":
// every card that landed gains the keyword on the card itself
// (Card.PerpetualKeywords, as Pearl Collector's does). Call it once, from a
// package-level var; the key is on-disk (ledgered "tail <key>").
func PerpetualKeywordOnDuplicates(key, keyword string) game.TailRef {
	return CardTail(key, func(ctx *Context, o game.TailOutcome) error {
		for _, id := range o.IDs {
			if err := ctx.Game.GainKeywordPerpetuallyForEffect(id, keyword); err != nil {
				return err
			}
		}
		return nil
	})
}
