package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Water Weird — Creature — Elemental Weird {3}{U}, 3/4 (Baldur's Gate
// Heroes, Alchemy):
//
//	"Whenever Water Weird deals combat damage to a player, put a +1/+1
//	 counter on Water Weird if the top card of your library is a nonland
//	 card. Otherwise, you may mill a card.
//	 {1}{U}: Water Weird gets +1/-1 until end of turn."
//
// The top card is read as the trigger resolves (CR 608.2c): it is not an
// intervening "if". A nonland top card gives the counter (to the same
// permanent only); a land, or an empty library, takes the "otherwise" branch,
// which is a yes/no question asked of the controller when there is a card to
// mill. The pump is Mistwalker's row.
//
// No simplification.
func init() {
	const label = "Water Weird — put a +1/+1 counter on it if the top card of your library is a nonland card; otherwise you may mill a card"
	effects.Register(effects.Spec{
		OracleID:     "581dfb53-87e0-4327-9043-b6df4ed3649f",
		Name:         "Water Weird",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer(label, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				top, ok := effects.OldB483TopCardOfYourLibrary(g, ctx.Controller())
				if ok && !top.IsLand() {
					if !effects.OnBattlefield(g, ctx.Source()) || g.AbilitySourceIsNewObjectForEffect(item) {
						return nil
					}
					return effects.AddCounter{Target: ctx.Source(), Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
				}
				if !ok {
					return nil
				}
				return effects.MayChoice{Question: "Water Weird — mill a card?", Then: waterWeirdMill, Mills: 1}.Apply(ctx)
			}),
		},
		Activated: []effects.ActivatedAbility{effects.ThisGetsRow("{1}{U}", 1, -1, "Water Weird")},
	})
}

// waterWeirdMill is the "otherwise, you may mill a card" answer. An on-disk key.
var waterWeirdMill = effects.MayYes("confirm/water-weird-mill", func(ctx *effects.Context, _ game.ConfirmAnswer) error {
	return effects.MillCards{N: 1}.Apply(ctx)
})
