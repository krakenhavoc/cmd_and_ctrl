package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Pit — Plane — The Abyss (March of the Machine Commander, S82 gap7
// f004, #6479):
//
//	"When you planeswalk to The Pit, each player creates their choice of a
//	 3/3 white Angel creature token with flying or a 6/6 black Demon
//	 creature token with flying, trample, and "At the beginning of your
//	 upkeep, sacrifice another creature. If you can't, this token deals 6
//	 damage to you."
//	 Whenever chaos ensues, each player sacrifices a nonartifact creature of
//	 their choice."
//
// A plane (ADR 0216 §6). The planeswalk trigger asks each player in turn
// order from the active player which token they want (CR 101.4), then
// every player's token is created at once; the Demon is Rite of
// Belzenlok's catalog token. The chaos ability (CR 311.7) is an edict over
// every player, the planar controller included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b60e8617-fc35-4c8a-beb0-4688b88484c4",
		Name:         "The Pit",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThis("The Pit — each player creates their choice of a 3/3 white Angel or a 6/6 black Demon token", effects.F004PitTokens),
			effects.TriggerEdict(effects.WheneverChaosEnsues("The Pit — each player sacrifices a nonartifact creature",
				effects.Do(effects.EachPlayerSacrifices{Match: effects.And(effects.Creature(), effects.Not(effects.Artifact())), Label: "a nonartifact creature"}))),
		},
	})
}
