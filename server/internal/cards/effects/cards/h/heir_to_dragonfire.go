package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Heir to Dragonfire — Creature — Human Warlock {1}{R}, 2/2 (Alchemy: Wilds
// of Eldraine, S82 GAP7 f132, #6479):
//
//	"{R}: Heir to Dragonfire gets +1/+0 until end of turn.
//	 {2}{R}, Reveal Heir to Dragonfire from your hand: Heir to Dragonfire
//	 perpetually becomes a Dragon, gets +3/+3, and gains flying."
//
// The first ability is Bellows Lizard's firebreathing. The second works from
// the hand only (revealing the card is part of its cost, Augment's shape) and
// is three perpetual changes to the card at once (S7-04): its creature types
// are replaced by Dragon (a layer 4 type-setting change, CR 205.1a, so it is
// no longer a Human Warlock), it gets +3/+3, and it gains flying. The change
// is the card's own, so it is a 5/5 Dragon with flying in the hand, on the
// stack and on the battlefield. A card that has left the hand by resolution
// is a new object and changes nothing (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "533f08a6-a004-4848-a5da-2a4946e00137",
		Name:         "Heir to Dragonfire",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{R}: Heir to Dragonfire gets +1/+0 until end of turn.",
				Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1}},
				Cost:    effects.ManaCost("{R}"),
				Effect:  effects.ThisGetsUntilEndOfTurn(1, 0, "Heir to Dragonfire — +1/+0 until end of turn"),
			},
			{
				Label:   "{2}{R}, Reveal Heir to Dragonfire from your hand: Heir to Dragonfire perpetually becomes a Dragon, gets +3/+3, and gains flying.",
				Zones:   []game.ZoneKind{game.ZoneHand},
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.Plus(effects.ManaCost("{2}{R}"), game.AbilityCost{RevealThis: true}),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if z := g.FindCardZoneForEffect(item.SourceCardID); z == nil || z.Kind != game.ZoneHand {
						return nil
					}
					return effects.PerpetuallyModifyCard(ctx, item.SourceCardID,
						game.SetCreatureTypesMod(ctx.TextSubtypes("Dragon")...), game.ModifyPTMod(3, 3), game.AddKeywordsMod("flying"))
				},
			},
		},
	})
}
