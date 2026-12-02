package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ShichifukujinThreeCountersBody is Shichifukujin Dragon's delayed half: "Put
// three +1/+1 counters on Shichifukujin Dragon at end of turn". The listed
// card is the Dragon; if it has left the battlefield by then nothing happens
// (CR 608.2b), and a creature that left and came back is not the same object
// (CR 400.7), which the stored object epoch catches.
var ShichifukujinThreeCountersBody = game.SimpleDelayedBody("shichifukujin-dragon/three-plus-one-counters", shichifukujinThreeCounters)

func shichifukujinThreeCounters(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range item.Targets {
		if t.Kind != game.TargetCard || !OnBattlefield(g, t.ID) {
			continue
		}
		if err := (AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: 3}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}
