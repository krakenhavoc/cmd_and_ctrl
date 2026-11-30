package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Erosion — Enchantment — Aura {U}{U}{U} (The Dark, S82 OLD b860, #5638):
//
//	"Enchant land
//	 At the beginning of the upkeep of enchanted land's controller, destroy that land unless that player
//	 pays {1} or 1 life."
//
// The land's controller, the upkeep's player, is asked first whether to pay {1}; one who declines or can't is
// asked whether to pay 1 life; one who declines that too loses the land. "That land" is the permanent the
// Aura enchanted when the trigger fired, as the object it was (CR 400.7), so a land that left and came back
// meanwhile is not destroyed. An Aura enchanting nothing never triggers.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "155ee24f-a458-4df4-86d5-5eb7396ebf45",
		Name:         "Erosion",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, effects.UpkeepOfEnchantedCreaturesController,
				"Erosion — destroy that land unless that player pays {1} or 1 life", erosionUpkeep),
		},
	})
}

func erosionUpkeep(g *game.Game, item *game.StackItem) error {
	land, player, ok := effects.OldB860EnchantedHost(g, item)
	if !ok {
		return nil
	}
	return effects.UpkeepPayUnless{
		Chooser:  player,
		Cost:     "{1}",
		Question: "Erosion — pay {1}, or be asked about paying 1 life, to keep your land?",
		Else:     erosionManaDeclined,
		Carry:    effects.OldB860CarryOf(land),
	}.Apply(effects.NewContext(g, item))
}

// erosionManaDeclined is the {1} not paid: the same player is asked about 1 life. On-disk keys: never
// renamed, never reused.
var erosionManaDeclined = effects.PayUnlessBranches("pay-unless/s82-old-b860-erosion-mana", nil,
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		words, action := effects.LifePayment(1).Prompt()
		return effects.UpkeepPayUnless{
			Chooser:  r.Chooser,
			Cost:     words,
			Action:   action,
			Question: "Erosion — pay 1 life to keep your land?",
			Else:     erosionLifeDeclined,
			Carry:    r.Carry,
		}.Apply(ctx)
	})

// erosionLifeDeclined is neither payment made: the land is destroyed if it is still the object that was
// enchanted.
var erosionLifeDeclined = effects.PayUnlessBranches("pay-unless/s82-old-b860-erosion-life", nil,
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		land, ok := effects.OldB860RefOf(r.Carry)
		if !ok || !effects.OldB860StillThat(ctx.Game, land) {
			return nil
		}
		return effects.DestroyTarget{Target: land.ID}.Apply(ctx)
	})
