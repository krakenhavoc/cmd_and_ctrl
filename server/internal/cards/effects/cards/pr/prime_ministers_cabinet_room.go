package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Prime Minister's Cabinet Room — Plane — Earth (Doctor Who, #5473):
//
//	"At the beginning of combat on your turn, up to one target creature you
//	 control becomes a copy of target creature an opponent controls.
//	 Will of the council — Whenever chaos ensues, starting with you, each
//	 player votes for a creature you don't control. Exile each creature with
//	 the most votes or tied for most votes."
//
// The copy has no stated duration (CR 611.2a, CopyIndefinite); with no creature
// of yours chosen nothing is copied. The vote is an open one in turn order from
// the controller (CR 701.38); a creature with no votes is never exiled, and a
// tie for most exiles every tied creature.
//
// No simplification.
func init() {
	begin := effects.AtBeginningOfYourCombat("Prime Minister's Cabinet Room — up to one target creature you control becomes a copy of target creature an opponent controls",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			mine, okMine := ctx.ClauseTarget(0)
			theirs, okTheirs := ctx.ClauseTarget(1)
			if !okMine || !okTheirs || mine.Kind != game.TargetCard || theirs.Kind != game.TargetCard {
				return nil
			}
			return effects.BecomeCopy{
				Targets:  []uuid.UUID{mine.ID},
				Of:       theirs.ID,
				Duration: effects.CopyIndefinite,
				Label:    "Prime Minister's Cabinet Room — becomes a copy",
			}.Apply(ctx)
		})
	begin.Targets = effects.Clauses(
		effects.TargetCreature("up to one target creature you control", effects.YouControl()).WithCount(0, 1),
		effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()),
	)
	effects.Register(effects.Spec{
		OracleID:     "b3acbacd-7e97-4bcf-9281-fffa5ea3e70b",
		Name:         "Prime Minister's Cabinet Room",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			begin,
			effects.TriggerWithSweep(effects.WheneverChaosEnsues("Prime Minister's Cabinet Room — will of the council: each player votes for a creature you don't control; exile each creature with the most votes or tied",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var ids []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.IsCreature() && c.Controller != item.Controller {
							ids = append(ids, c.InstanceID)
						}
					}
					if len(ids) == 0 {
						return nil
					}
					return effects.Vote{
						Question: "Prime Minister's Cabinet Room — vote for a creature its controller doesn't control",
						Options:  effects.VoteForPermanents(g, ids),
						Then:     primeMinisterVoted,
					}.Apply(ctx)
				}), game.Sweep{Matches: game.SweepCreatures, How: game.SweepExile, Partial: true, OpponentsOnly: true}),
		},
	})
}

var primeMinisterVoted = effects.VoteResultThen("vote/prime-ministers-cabinet-room", func(ctx *effects.Context, r game.VoteResult) error {
	most := 0
	for i := range r.Options {
		most = max(most, r.Votes(i))
	}
	if most == 0 {
		return nil
	}
	for i := range r.Options {
		id := effects.VotedPermanent(r, i)
		if r.Votes(i) == most && id != uuid.Nil && effects.OnBattlefield(ctx.Game, id) {
			if err := (effects.ExileTarget{Target: id}).Apply(ctx.AsGroupMember()); err != nil {
				return err
			}
		}
	}
	return nil
})
