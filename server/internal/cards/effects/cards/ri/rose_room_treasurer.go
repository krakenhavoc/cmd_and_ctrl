package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rose Room Treasurer — Creature — Ogre Warrior {3}{R}, 4/3 (#5368):
//
//	"Alliance — Whenever another creature you control enters, create a
//	 Treasure token if this is the first or second time this ability has
//	 resolved this turn. Otherwise, you may pay {X}. When you do, this
//	 creature deals X damage to any target."
//
// Which sentence applies is Vito's read: the engine's per-object tally of
// how many times this ability has resolved this turn, counting the
// resolution in progress. The third and later resolutions are Electro's
// "you may pay {X}. When you do" (MayPayX): X is chosen as the trigger
// resolves (CR 608.2d), paying nothing declines, and paying makes a CR
// 603.12 reflexive trigger that picks any target as it goes on the stack
// and carries X.
//
// The row is a Do step that declares its footprint (#8534): the Treasure,
// read only while every item of the row in the batch is within the first
// two resolutions this turn. Its condition is the shared "another
// creature you control enters" predicate, so the registry declares its
// creature entry filter (#8340).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d73f02e0-53fa-4437-ab3a-89a9a1db27c5",
		Name:         "Rose Room Treasurer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, effects.AnotherCreatureEnteredUnderYourControl, roseRoomTreasurerLabel, effects.Do(effects.WhileResolvedAtMost{
				N:    2,
				Then: []effects.Applier{effects.CreateToken{Template: effects.TreasureToken(), N: 1}},
				Otherwise: effects.MayPayX{
					Cost:  "{X}",
					Label: "Rose Room Treasurer",
					Buys:  "deal X damage to any target",
					Goal:  effects.XAsHighAsYouCan,
					Unit:  game.PayAmountDamage,
					Then:  roseRoomTreasurerPaid,
				},
			})),
		},
	})
}

const roseRoomTreasurerLabel = "Rose Room Treasurer — create a Treasure token, or you may pay {X} to deal X damage to any target"

// roseRoomTreasurerPaid is the paid half, keyed: the X paid rides the prompt.
var roseRoomTreasurerPaid = effects.PayUnlessBranches("pay-unless/rose-room-treasurer-damage",
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		if r.Number <= 0 {
			return nil
		}
		return effects.ReflexiveTrigger{
			Label:  "Rose Room Treasurer — this creature deals X damage to any target",
			Body:   roseRoomTreasurerDamageBody,
			Params: game.EffectParams{Amount: r.Number},
		}.Apply(ctx)
	}, nil)

// roseRoomTreasurerDamageBody is the reflexive trigger: Params.Amount
// damage from this creature to the chosen target.
var roseRoomTreasurerDamageBody = game.ReflexiveBody("rose-room-treasurer/damage", effects.BreechesBlastEffect,
	effects.ConstTargets(func() *game.TargetSpec { return effects.TargetAny() }))
