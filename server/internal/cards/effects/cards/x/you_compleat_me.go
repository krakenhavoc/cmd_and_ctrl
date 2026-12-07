package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// You Compleat Me — Sorcery {1}{B}{B} (Mystery Booster 2 playtest card,
// S82 GAP8b, #6479):
//
//	"If your life total is greater than 10, it becomes 10. For the rest of
//	 the game, your maximum life total is 10. You get an emblem with "Pay 2
//	 life: Add one mana of any color" and "At the beginning of your upkeep,
//	 you draw a card and you lose 1 life.""
//
// A life total that becomes 10 loses the difference (CR 119.5: "the player
// gains or loses the necessary amount of life to end up with the new
// total"), so a life-loss trigger sees it. The maximum is Player.MaxLife
// (game/max_life.go), read by the life window every gain goes through: a
// gain raises the total only up to 10 and a gain at 10 gains nothing. A
// second copy keeps the cap at 10 (the lower cap stands) and gives a second
// emblem.
//
// The emblem's first ability is a mana ability (CR 605.1a) that functions
// from the command zone (CR 114.4): its owner activates it as a player mana
// ability (game/player_mana_emblem.go), paying 2 life, which needs a life
// total of at least 2 (CR 119.4), and names the colour. Its second is Phyrexian
// Arena's upkeep trigger.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "01ac8323-28c5-4ab6-984c-5067aacb89c5",
		Name:         "You Compleat Me",
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			me := item.Controller
			if p := ctx.PlayerByID(me); p != nil && p.Life > 10 {
				if err := effects.B31LifeBecomes(ctx, me, 10); err != nil {
					return err
				}
			}
			ctx.Game.LimitMaxLifeTotalForEffect(me, 10)
			return effects.CreateEmblem{}.Apply(ctx)
		},
		Emblem: &effects.EmblemSpec{
			Label: "You Compleat Me emblem",
			Text:  "Pay 2 life: Add one mana of any color. At the beginning of your upkeep, you draw a card and you lose 1 life.",
			ManaAbilities: []effects.ManaAbility{{
				Cost:     effects.ManaAbilityCost{Life: 2},
				Produced: "{W|U|B|R|G}",
				Label:    "Pay 2 life: Add one mana of any color.",
			}},
			Triggered: []game.TriggeredAbility{
				effects.AtYourUpkeep("You Compleat Me emblem — you draw a card and you lose 1 life", effects.B36DrawAndLoseOne),
			},
		},
	})
}
