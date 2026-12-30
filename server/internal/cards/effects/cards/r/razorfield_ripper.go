package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Razorfield Ripper — Artifact Creature — Equipment Rhino {2}{W}, 3/3:
//
//	"Whenever this creature or equipped creature attacks, you get {E}
//	 (an energy counter), then it gets +X/+X until end of turn, where X
//	 is the amount of {E} you have.
//	 Reconfigure—Pay {2} or {E}{E}{E}."
//
// The trigger gets the energy first and counts afterwards, so the
// counter it just gave is in X. "It" is the creature that attacked, and
// one that left before the trigger resolved still gets the energy but no
// pump.
//
// "Pay {2} or {E}{E}{E}" is a choice of cost, so each half of reconfigure
// is two rows, one per payment (ReconfigureOneOf, #2639). The energy rows
// pay through the ADR 0129 cost component.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ef842299-8a31-4793-9142-2bcd7a8b2fab",
		Name:         "Razorfield Ripper",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #10293: the bot reads the pump an attack by the equipped
			// creature gets, X its controller's energy after this {E}.
			effects.TriggerWithPurpose(effects.On(game.EventAttack, effects.ThisOrEquippedCreatureAttacks,
				"Razorfield Ripper — you get {E}, then it gets +X/+X", razorfieldRipperEnergyPump),
				game.Purpose{Fires: game.FiresHostAttacks, Energy: 1, AttackerPump: &game.Pump{}, AttackerPumpPerEnergy: true}),
		},
		Activated: effects.ReconfigureOneOf("Reconfigure—Pay {2} or {E}{E}{E}",
			effects.ReconfigureOption{Pay: "{2}", Cost: effects.ManaCost("{2}")},
			effects.ReconfigureOption{Pay: "{E}{E}{E}", Cost: effects.PayEnergy(3)},
		),
	})
}

func razorfieldRipperEnergyPump(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if err := (effects.GetEnergy{N: 1}).Apply(ctx); err != nil {
		return err
	}
	x := 0
	if p := g.PlayerByIDForEffect(ctx.Controller()); p != nil {
		x = p.Energy
	}
	return effects.PumpTriggeringCreatureUntilEOT(ctx, x, x, "Razorfield Ripper — +X/+X")
}
