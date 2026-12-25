package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Crime Scene — Plane — Ravnica (Unknown Event playtest, GAP7 seam S7-02; S82
// GAP7 batch f194, #6479):
//
//	"While voting, you may vote an additional time.
//	 When you planeswalk here and whenever chaos ensues, each player secretly
//	 votes for a creature and then the results are revealed. Destroy each
//	 creature that received the most votes or tied for most votes. Put two
//	 +1/+1 counters on each other creature that received at least one vote."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The static is
// CR 701.38d's extra vote (ExtraVoteYouMay, Ballot Broker's), read from the
// face-up plane (council_vote.go, extraVotesLocked): after the planar
// controller's own ballot they may cast one more, for the same creature or
// another. The ability is ONE trigger for both events. The vote is a secret
// object vote over every creature on the battlefield as it resolves
// (Trap the Trespassers' shape, ADR 0180); with no creature nobody votes. The
// tally destroys every creature that tied for the most votes, then puts two
// counters on each other creature that got any (a creature that survived the
// destroy as an indestructible leader is not "other"). With no vote cast
// nothing happens.
//
// No simplification.
func init() {
	const label = "Crime Scene — each player secretly votes for a creature; destroy each creature with the most votes and put two +1/+1 counters on each other creature with a vote"
	effects.Register(effects.Spec{
		OracleID:     "a8eb8052-6be5-4b3f-8741-0e5dc4431db8",
		Name:         "Crime Scene",
		Completeness: effects.CompletenessFull,
		ExtraVote:    game.ExtraVoteYouMay,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, Partial: true}},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithSweep(effects.WhenYouPlaneswalkToThisAndWheneverChaosEnsues(label, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				var ids []uuid.UUID
				for _, c := range g.Battlefield.Cards {
					if c.IsCreature() {
						ids = append(ids, c.InstanceID)
					}
				}
				return effects.Vote{
					Question: "Crime Scene — secretly vote for a creature",
					Options:  effects.VoteForPermanents(g, ids),
					Secret:   true,
					Then:     crimeSceneVoted,
				}.Apply(ctx)
			}), game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, Partial: true}),
		},
	})
}

// crimeSceneRecord is the creatures that were voted for: the IDs, and 1 for
// each that tied for the most votes, 0 for each other.
const crimeSceneRecord = "crime-scene/voted"

var crimeSceneVoted = effects.VoteResultThen("vote/crime-scene", func(ctx *effects.Context, r game.VoteResult) error {
	most := 0
	for i := range r.Options {
		most = max(most, r.Votes(i))
	}
	if most == 0 {
		return nil
	}
	var ids []uuid.UUID
	var top []int
	for i := range r.Options {
		n, id := r.Votes(i), effects.VotedPermanent(r, i)
		if n == 0 || id == uuid.Nil || !effects.OnBattlefield(ctx.Game, id) {
			continue
		}
		ids = append(ids, id)
		if n == most {
			top = append(top, 1)
		} else {
			top = append(top, 0)
		}
	}
	ctx.RecordStep(crimeSceneRecord, ids, top...)
	return crimeSceneSteps.Run(ctx)
})

// crimeSceneSteps is the destroy and then the counters: the counters wait for
// a prompt the destroy asks (a CR 616 order; CR 608.2c).
var crimeSceneSteps = effects.RegisterThenSteps("then-steps/crime-scene",
	effects.Instruction(func(ctx *effects.Context) error {
		rec := ctx.StepRecord(crimeSceneRecord)
		doomed := map[uuid.UUID]bool{}
		for i, id := range rec.IDs {
			if i < len(rec.Ns) && rec.Ns[i] == 1 {
				doomed[id] = true
			}
		}
		if len(doomed) == 0 {
			return nil
		}
		return effects.DestroyAllMatching{
			Match: func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return doomed[c.InstanceID] },
		}.Apply(ctx)
	}),
	effects.Instruction(func(ctx *effects.Context) error {
		rec := ctx.StepRecord(crimeSceneRecord)
		for i, id := range rec.IDs {
			if i >= len(rec.Ns) || rec.Ns[i] == 1 || !effects.OnBattlefield(ctx.Game, id) {
				continue
			}
			if err := (effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: 2}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	}),
)
