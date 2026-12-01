package cardsco

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cyclone — Enchantment {2}{G}{G} (Arabian Nights, S82 OLD batch 893, #5641):
//
//	"At the beginning of your upkeep, put a wind counter on this enchantment, then sacrifice this
//	 enchantment unless you pay {G} for each wind counter on it. If you pay, this enchantment deals
//	 damage equal to the number of wind counters on it to each creature and each player."
//
// The counter goes on first, so the first upkeep costs {G}. The payment is one prompt for {G} per
// counter; paying has the Cyclone deal that much damage to each creature and each player in one
// damage instance, declining (or being short) sacrifices it. A Cyclone that has gone before the
// prompt resolves is read from its last-known counters (CR 608.2h) and sacrifices nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fc9e82b2-f148-431b-9312-97b7101cffe4",
		Name:         "Cyclone",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Cyclone — put a wind counter on it, then sacrifice it unless you pay {G} for each wind counter on it",
				func(g *game.Game, item *game.StackItem) error {
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					ctx := effects.NewContext(g, item)
					if err := (effects.AddCounter{Target: item.SourceCardID, Kind: "wind", N: 1}).Apply(ctx); err != nil {
						return err
					}
					n := effects.S82OldB893WindCounters(g, item.SourceCardID)
					return effects.UpkeepPayUnless{
						Chooser:  item.Controller,
						Cost:     strings.Repeat("{G}", n),
						Question: "Cyclone — pay " + strings.Repeat("{G}", n) + ", or sacrifice it?",
						Else:     cycloneAnswer,
					}.Apply(ctx)
				}),
		},
	})
}

// cycloneAnswer is both branches of the payment: paid, the Cyclone deals damage equal to its wind
// counters to each creature and each player; unpaid, it is sacrificed if it is still there.
var cycloneAnswer = effects.PayUnlessBranches("pay-unless/cyclone-wind",
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		return effects.B23DamageEachCreatureAndEachPlayer(ctx, effects.S82OldB893WindCounters(ctx.Game, r.Source))
	},
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		if !effects.OnBattlefield(ctx.Game, r.Source) {
			return nil
		}
		return effects.SacrificePermanent{Target: r.Source}.Apply(ctx)
	})
