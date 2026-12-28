package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Misty Mountains Cold — Enchantment — Saga {2}{R} (The Hobbit):
//
//	"(As this Saga enters and after your draw step, add a lore counter.
//	 Sacrifice after IV.)
//	 I, II, III, IV — Create a Treasure token. Then if you control four
//	 or more Treasures, sacrifice this Saga. If you do, create a 6/6 red
//	 Dragon creature token with flying."
//
// Four chapters with one body. The Treasure is made first and the count
// is read after it exists, so the new Treasure counts (a Treasure token
// is a permanent with the subtype Treasure, however it came to be). The
// sacrifice is mandatory once the count is met, and the Dragon follows
// only if the Saga actually went (SacrificeThisThen: "if you do"): a Saga
// that already left the battlefield in response makes no Dragon. The
// Dragon is Utvara Hellkite's token at size six.
//
// No simplification.
func init() {
	const label = "The Misty Mountains Cold — create a Treasure; with four or more Treasures, sacrifice this Saga and create a 6/6 red Dragon with flying"
	chapter := effects.Do(effects.CreateToken{Template: effects.TreasureToken(), N: 1}, effects.Instruction(mistyMountainsColdCount))
	chapters := make([]game.TriggeredAbility, 0, 4)
	for n := 1; n <= 4; n++ {
		chapters = append(chapters, effects.ChapterTrigger(n, label, chapter))
	}
	effects.Register(effects.Spec{
		OracleID:     "c50282bd-4b57-4c7b-9598-ea67ba49248b",
		Name:         "The Misty Mountains Cold",
		Completeness: effects.CompletenessFull,
		Triggered:    chapters,
	})
}

// mistyMountainsColdSacrifice is "sacrifice this Saga. If you do, create a
// 6/6 red Dragon creature token with flying". An on-disk key.
var mistyMountainsColdSacrifice = effects.SacrificeThisThen("then/the-misty-mountains-cold-dragon", func(ctx *effects.Context) error {
	return effects.CreateToken{Template: effects.B14RedDragonToken(6), N: 1}.Apply(ctx)
})

// mistyMountainsColdCount is every chapter's second sentence, the Treasure it
// just made counted.
func mistyMountainsColdCount(ctx *effects.Context) error {
	if len(effects.PermanentsControlledByMatching(ctx.Game, ctx.Controller(), effects.Subtype("Treasure"))) < 4 {
		return nil
	}
	return mistyMountainsColdSacrifice(ctx.Game, ctx.Item)
}
