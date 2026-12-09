package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Name Sticker" Goblin — Creature — Goblin Guest {2}{R}, 2/2 (Unfinity,
// Arena Alchemy; #6479):
//
//	"When this creature enters from anywhere other than a graveyard or
//	 exile, if it's on the battlefield and you control 9 or fewer
//	 creatures named "Name Sticker" Goblin, roll a 20-sided die.
//	 1-6 | Add {R}{R}{R}{R}.
//	 7-14 | Add {R}{R}{R}{R}{R}.
//	 15-20 | Add {R}{R}{R}{R}{R}{R}."
//
// The entry is read off the ETB event's EnteredFrom zone (a creature put
// onto the battlefield from a graveyard or from exile does not trigger).
// The intervening "if" (CR 603.4) is checked as it triggers and again as it
// resolves: the Goblin itself still on the battlefield, and at most nine
// creatures with that name under your control, itself included. The d20 goes
// through the one dice door; the results table reads the sum of the roll
// (CR 706.3a) and the mana is added as the roll's tail resolves.
//
// No simplification.
const nameStickerGoblin = "\"Name Sticker\" Goblin"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "acee1d16-1651-4e2c-8138-cc6456c4ee71",
		Name:         nameStickerGoblin,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(effects.CondBoard{Name: "it's on the battlefield and you control 9 or fewer creatures named \"Name Sticker\" Goblin", Test: nameStickerCondition},
				effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return ev.CardID == source.InstanceID && ev.EnteredFrom != game.ZoneGraveyard && ev.EnteredFrom != game.ZoneExile
				}, "\"Name Sticker\" Goblin — roll a d20 and add red mana", effects.Do(effects.RollDice{Sides: 20, N: 1, Then: nameStickerRolled}))),
		},
	})
}

// nameStickerCondition is "if it's on the battlefield and you control 9 or
// fewer creatures named "Name Sticker" Goblin".
func nameStickerCondition(ctx *effects.Context) bool {
	onBattlefield := false
	n := 0
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.InstanceID == ctx.Source() {
			onBattlefield = true
		}
		if c.Controller == ctx.Controller() && c.IsCreature() && game.PermanentHasName(c, nameStickerGoblin) {
			n++
		}
	}
	return onBattlefield && n <= 9
}

// nameStickerRolled is the results table: 1-6 four, 7-14 five, 15-20 six
// red mana. An on-disk key: never renamed, never reused.
var nameStickerRolled = effects.CardTail("dice/name-sticker-goblin-rolled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	switch r := effects.DiceResult(o); {
	case r <= 6:
		return effects.AddMana{Produced: "{R}{R}{R}{R}"}.Apply(ctx)
	case r <= 14:
		return effects.AddMana{Produced: "{R}{R}{R}{R}{R}"}.Apply(ctx)
	default:
		return effects.AddMana{Produced: "{R}{R}{R}{R}{R}{R}"}.Apply(ctx)
	}
})
