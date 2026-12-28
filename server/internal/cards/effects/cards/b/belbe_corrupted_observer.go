package cardsb

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Belbe, Corrupted Observer — Legendary Creature — Phyrexian Zombie Elf {B}{G},
// 2/2 (Commander Legends):
//
//	"At the beginning of each postcombat main phase, the active player adds
//	 {C}{C} for each of your opponents who lost life this turn. (Damage causes
//	 loss of life.)"
//
// One trigger on every player's postcombat main phase (an added second combat's
// extra main phase counts: "each postcombat main phase"). The count is read as
// the trigger resolves: Belbe's controller's opponents whose life lost this turn is
// above zero, those who have left the game included (the turn tally counts
// damage too, CR 120.3a). The mana goes to the active player, not to Belbe's controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f1c303d8-6d77-4bc6-82d1-2a409a6f2cfd",
		Name:         "Belbe, Corrupted Observer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtEachStep(game.StepPostcombatMain,
				"Belbe, Corrupted Observer — the active player adds {C}{C} for each of your opponents who lost life this turn",
				func(g *game.Game, item *game.StackItem) error {
					if effects.OpponentsWhoLostLifeThisTurn(g, item.Controller, 1) == 0 {
						return nil
					}
					return belbeActivePlayer.Apply(effects.NewContext(g, item),
						"Belbe, Corrupted Observer — choose the active player who adds the mana", game.ControlForBenefit)
				}),
		},
	})
}

// belbeActivePlayer adds the mana for the one active player the trigger
// refers to (CR 805.9: Belbe's controller chooses which, under shared
// team turns). The count is read again as the mana is added.
var belbeActivePlayer = effects.TheActivePlayerThen("option-pick/belbe-corrupted-observer-active-player", func(ctx *effects.Context, active uuid.UUID) error {
	n := effects.OpponentsWhoLostLifeThisTurn(ctx.Game, ctx.Controller(), 1)
	if n == 0 {
		return nil
	}
	return effects.AddMana{Player: active, Amount: effects.ManaN(2*n, "C")}.Apply(ctx)
})
