package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Scute Swarm — Creature — Insect {2}{G}, 1/1:
//
//	"Landfall — Whenever a land you control enters, create a 1/1
//	 green Insect creature token. If you control six or more lands,
//	 create a token that's a copy of this creature instead."
//
// The batch-01 triage filed it under "protection / prevention /
// copying", and the copying half is what it really wanted:
// `CreateTokenCopy` (S16.5, and since #762 running the full entry
// pipeline) copies the Swarm, landfall ability and all, which is what
// makes the sixth land the point at which this stops being a Squirrel
// Nest and starts being a win condition.
//
// Three details the printed card decides and this follows:
//
//   - The land count is read as the TRIGGER RESOLVES, not when it was
//     put on the stack. The land that caused the trigger is on the
//     battlefield by then and counts itself, so the sixth land is the
//     first one that makes a copy.
//   - "Instead" is exclusive: at six lands the plain Insect is not
//     made.
//   - A copy is of THIS CREATURE — the Swarm's copiable values, so a
//     +1/+1 counter or an Aura on it is not copied (CR 707.2), and a
//     Swarm that has left the battlefield copies nothing rather than
//     erroring.
//
// The tokens are made one per land, so a Scapeshift or a
// Ramunap Excavator turn makes a trigger per land, each re-reading
// the count.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "aa854d50-444c-49d9-bfb1-5476b33c1c0b",
		Name:         "Scute Swarm",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.LandfallPaying("Scute Swarm — create an Insect, or a copy at six lands", game.LandfallPayoff{Tokens: 1}, scuteSwarmLandfall),
		},
	})
}

// scuteSwarmLandfall is the landfall body: a copy of the Swarm at six
// or more lands, a plain 1/1 green Insect below that.
// scuteSwarmLandfall is a Do so the trigger-order check can read it
// (#8708): the land count, then an Insect or a copy of the Swarm, each
// declared as if it ran.
var scuteSwarmLandfall = effects.Do(effects.IfElse{
	Cond: effects.CondLands{Name: "you control six or more lands", Test: func(ctx *effects.Context) bool {
		return effects.B02CountLandsControlledBy(ctx.Game, ctx.Controller()) >= 6
	}},
	Then: []effects.Applier{effects.CreateTokenCopyOfThis{}},
	Else: []effects.Applier{effects.CreateToken{Template: effects.TokenCard("1/1 green Insect"), N: 1}},
})
