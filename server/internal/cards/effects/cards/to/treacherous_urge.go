package cardsto

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Treacherous Urge — Instant {4}{B} (Planar Chaos, S82, #5595):
//
//	"Target opponent reveals their hand. You may put a creature card from it
//	 onto the battlefield under your control. That creature gains haste.
//	 Sacrifice it at the beginning of the next end step."
//
// The reveal and the optional pick are the revealed-hand pick (Word of
// Command's Keep), narrowed to creature cards. The chosen card enters from
// the opponent's hand under the caster's control (CR 110.2), and the keyed
// tail that runs once it has entered gives it haste and schedules its
// sacrifice for the next end step (Sneak Attack's tail).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f44f2d2d-7899-4cf4-baf0-64d5bef60006",
		Name:         "Treacherous Urge",
		Purpose:      game.Purpose{Answers: game.AnswerCombatGrant | game.AnswerMakesBlocker},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ChooseFromRevealedHand{
				Player:   effects.TargetedPlayer(ctx),
				Filter:   effects.Creature(),
				Label:    "creature card",
				Optional: true,
				Keep:     true,
				Then:     treacherousUrgePut,
			}.Apply(ctx)
		},
	})
}

var treacherousUrgePut = effects.RevealedPickThen("revealed-pick/treacherous-urge-put",
	func(ctx *effects.Context, pick game.RevealedPick) error {
		if len(pick.Chosen) == 0 {
			return nil
		}
		return ctx.Game.PutFromHandOntoBattlefieldKeyedForEffect(pick.Chosen[0].InstanceID,
			game.HandEntryOptions{Controller: pick.Chooser},
			game.KeyedTail{Ref: treacherousUrgeEntered, Player: pick.Chooser, Source: pick.Source})
	})

// treacherousUrgeEntered gives the creature haste and schedules its
// sacrifice. An on-disk key: never renamed, never reused.
var treacherousUrgeEntered = effects.PutFromHandTail("treacherous-urge/entered", func(ctx *effects.Context, res effects.PutFromHandResult) error {
	if res.Entered == uuid.Nil {
		return nil
	}
	c, ok := effects.BattlefieldCardForEffect(ctx.Game, res.Entered)
	if !ok {
		return nil
	}
	if err := (effects.GrantKeywordUntilEOT{Target: res.Entered, Keywords: []string{"haste"},
		Label: "Treacherous Urge — haste"}).Apply(ctx); err != nil {
		return err
	}
	return effects.ScheduleDelayedTrigger{
		Label:  "Treacherous Urge — sacrifice the creature",
		Body:   effects.StdB66MeekAttackSacrifice,
		Params: game.EffectParams{Object: game.ObjectRef{ID: res.Entered, Epoch: c.ObjectEpoch}},
	}.Apply(ctx)
})
