package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Knight of Lost Causes — Creature — Human Knight {W}{W}, 2/2 (Mystery
// Booster 2 playtest, #5465):
//
//	"Vigilance
//	 As long as you are way behind, Knight of Lost Causes gets +3/+3 and has
//	 indestructible. (You are way behind if, at any point during this turn,
//	 an opponent had 10 or more life than you, controlled at least three
//	 more creatures than you, or had at least three more cards in hand than
//	 you.)"
//
// "Way behind" is game.WayBehind: a latch on the turn's tally, looked at as
// the turn begins and after every event, so a moment earlier in the turn
// still counts after the table has evened out, and the Knight need not have
// been on the battlefield then. The bonus is a layer-7c boost and a layer-6
// keyword on itself, both read off its controller.
//
// "Way behind" moves with life totals and hands (and the battlefield, which
// always refreshes the layers), so each static declares DependsOnLifeTotal
// and DependsOnHandSize.
//
// No simplification.
func init() {
	wayBehind := func(s game.StaticAbility) game.StaticAbility {
		s.DependsOnLifeTotal = true
		s.DependsOnHandSize = true
		return s
	}
	self := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return target != nil && source != nil && target.InstanceID == source.InstanceID && g.WayBehind(source.Controller)
	}
	effects.Register(effects.Spec{
		OracleID:        "9416bfc9-53bf-4213-b6f2-bcdbb5762ad4",
		Name:            "Knight of Lost Causes",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Static: []game.StaticAbility{
			wayBehind(effects.Labelled(effects.B16Anthem(self, 3, 3), "As long as you are way behind, Knight of Lost Causes gets +3/+3.")),
			wayBehind(effects.Labelled(effects.B16GrantKeywords(self, "indestructible"), "As long as you are way behind, Knight of Lost Causes has indestructible.")),
		},
	})
}
