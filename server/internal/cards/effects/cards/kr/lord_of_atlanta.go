package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lord of Atlanta — Creature — Merfolk Gamer {U}{U}, 2/2 (Unknown Event, S82 gap7
// f164, #6479):
//
//	"Other Merfolk and playtest creatures you control get +1/+1 and have
//	 townwalk. (They can't be blocked as long as defending player controls a
//	 Town.)"
//
// A lord over two groups at once: the other creatures you control that are
// Merfolk (effective subtypes, so a changeling counts; the word is read
// through source.TextSubtype, so a text change reaches it, CR 612.2) or whose card is a
// playtest printing (game.PrintedFacts, S7-10). Townwalk is the landwalk family's
// token for the Town land type (CR 702.14).
//
// No simplification.
func init() {
	applies := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target != nil && source != nil && target.InstanceID != source.InstanceID &&
			target.Controller == source.Controller && target.IsCreature() &&
			(target.HasSubtype(source.TextSubtype("Merfolk")) || target.PrintedPlaytest())
	}
	effects.Register(effects.Spec{
		OracleID:     "f0e46721-580e-4b6f-acef-a39186f07545",
		Name:         "Lord of Atlanta",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{
				Label:     "Other Merfolk and playtest creatures you control get +1/+1.",
				Layer:     game.Layer7PT,
				SubLayer:  game.SubLayer7C_Modify,
				AppliesTo: applies,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Power++
					c.Toughness++
				},
			},
			func() game.StaticAbility {
				ab := effects.KeywordGrant(applies, game.LandwalkToken("Town"))
				ab.Label = "Other Merfolk and playtest creatures you control have townwalk."
				return ab
			}(),
		},
	})
}
