package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Angelic Harold — Legendary Creature — Angel Performer {1}{W}{U}, 2/2
// (Unfinity, #6479 f158):
//
//	"Flying
//	 When Angelic Harold enters, you may put a name sticker on a nonland
//	 permanent you own.
//	 Each creature you control with three or more words in its name gets
//	 +1/+1."
//
// The sticker is the stickers engine's (ADR 0208), "you may" included. The
// static is a layer 7c modify over the creatures you control whose name, as
// the layers give it, has three or more words (a hyphenated word is one
// word); Harold's own two words do not count.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4fed8066-4597-4ebb-ac88-6622cf007d81",
		Name:            "Angelic Harold",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Angelic Harold — you may put a name sticker on a nonland permanent you own",
				effects.Do(effects.PutASticker{On: effects.StickerOnNonlandPermanentYouOwn, Kinds: []game.StickerKind{game.StickerName}})),
		},
		Static: []game.StaticAbility{effects.F158CreaturesYouControlWithThreeOrMoreWords()},
	})
}
