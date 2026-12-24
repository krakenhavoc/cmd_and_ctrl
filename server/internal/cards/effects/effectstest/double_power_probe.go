package effectstest

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// DoublePowerAndCounterProbe is a creature with two rows off another
// creature entering under its controller: "double this creature's power
// until end of turn" and "put a +1/+1 counter on this creature". Both
// touch the probe, and a counter then a double is not a double then a
// counter, so the pair asks to be ordered (#7836).
const DoublePowerAndCounterProbe = "test-7836-double-power-and-counter"

func init() {
	another := func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return effects.B13AnotherCreatureYouControlEntered(ev, source, g)
	}
	effects.Register(effects.Spec{
		OracleID: DoublePowerAndCounterProbe,
		Name:     "Double Power Probe",
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, another, "Double Power Probe — double this creature's power",
				effects.Cmdr2B23DoubleThisPower("Double Power Probe — double power")),
			effects.On(game.EventETB, another, "Double Power Probe — put a +1/+1 counter on this creature",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
	})
}
