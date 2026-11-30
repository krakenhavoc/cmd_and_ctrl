package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gabriel Angelfire — Legendary Creature — Angel {3}{G}{G}{W}{W}, 4/4 (Legends, S82 OLD batch 872):
//
//	"At the beginning of your upkeep, choose flying, first strike, trample, or
//	 rampage 3. Gabriel Angelfire gains that ability until your next upkeep.
//	 (Whenever a creature with rampage 3 becomes blocked, it gets +3/+3 until end
//	 of turn for each creature blocking it beyond the first.)"
//
// The controller picks as the trigger resolves; the grant is a scoped effect
// that ends as their next upkeep begins (CR 611.2b), before that upkeep's
// trigger is put on the stack, so each upkeep starts from a fresh choice.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e8521fdf-0896-4747-8c66-ea3bb69eb876",
		Name:         "Gabriel Angelfire",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Gabriel Angelfire — choose flying, first strike, trample, or rampage 3", effects.OldB872GabrielUpkeep),
		},
	})
}
