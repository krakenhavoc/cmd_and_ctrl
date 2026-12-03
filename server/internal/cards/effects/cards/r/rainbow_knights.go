package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rainbow Knights — Creature — Knights {W}{W}, 2/1 (Astral, digital):
//
//	"When Rainbow Knights comes into play, it gains protection from a random
//	 color permanently.
//	 {1}: First strike until end of turn.
//	 {W}{W}: +0/+0, +1/+0 or +2/+0 until end of turn chosen at random."
//
// The colour is one of the five, drawn from the keyed pick stream as the
// trigger resolves; the protection has no duration, so it lasts while this is
// the same permanent. The {W}{W} ability draws 0, 1 or 2 as it resolves, each
// equally likely, and adds that much power until end of turn (nothing for 0).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5ae62bf3-ab1e-4968-ad7d-6f06a7254cfa",
		Name:         "Rainbow Knights",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Rainbow Knights — gains protection from a random color permanently", func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				ctx := effects.NewContext(g, item)
				color := effects.OldF091RandomColor(ctx)
				token := game.ProtectionFromColor(color)
				if token == "" {
					return nil
				}
				return effects.ScopedEffectFor{
					Target:   item.SourceCardID,
					Mods:     []game.Mod{game.AddKeywordsMod(token)},
					Duration: g.PinnedTo(game.IndefiniteDuration(), item.SourceCardID),
					Label:    "Rainbow Knights — " + token,
				}.Apply(ctx)
			}),
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{1}: First strike until end of turn.",
				Purpose: game.Purpose{Answers: game.AnswerPump},
				Cost:    effects.ManaCost("{1}"),
				Effect:  effects.ThisGainsKeywordUntilEndOfTurn("first strike", "Rainbow Knights — first strike"),
			},
			{
				Label:   "{W}{W}: +0/+0, +1/+0 or +2/+0 until end of turn chosen at random.",
				Purpose: game.Purpose{Answers: game.AnswerPump},
				Cost:    effects.ManaCost("{W}{W}"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					n := effects.OldF091RandomIndex(effects.NewContext(g, item), 3)
					if n <= 0 {
						return nil
					}
					return effects.ThisGetsUntilEndOfTurn(n, 0, "Rainbow Knights — +"+string(rune('0'+n))+"/+0")(g, item)
				},
			},
		},
	})
}
