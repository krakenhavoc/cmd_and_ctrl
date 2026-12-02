package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dismantle — Sorcery {2}{R} (Darksteel, S82 OLD, #5605):
//
//	"Destroy target artifact. If that artifact had counters on it, put that many
//	 +1/+1 counters or charge counters on an artifact you control."
//
// The counters are counted as the spell resolves, before the destruction (CR
// 608.2h), of every kind together; the count stands whether or not the artifact
// is destroyed. Then its controller picks the artifact (asked only with more than
// one to choose from; it is not targeted) and the kind of counter.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5f4d0a43-ff5b-4f75-9144-a218ec352489",
		Name:         "Dismantle",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("target artifact", effects.Artifact()),
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			n := 0
			if c, ok := ctx.Game.LookupCardForEffect(id); ok {
				for _, k := range c.Counters {
					n += k
				}
			}
			if err := effects.DestroyTheTargetPermanent(item, ctx); err != nil {
				return err
			}
			if n <= 0 {
				return nil
			}
			var mine []uuid.UUID
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if c.Controller == ctx.Controller() && c.IsArtifact() {
					mine = append(mine, c.InstanceID)
				}
			}
			switch len(mine) {
			case 0:
				return nil
			case 1:
				return dismantleAskKind(ctx.Game, ctx.Controller(), ctx.Source(), mine[0], n)
			}
			ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
				Chooser:    ctx.Controller(),
				FromPlayer: ctx.Controller(),
				Source:     ctx.Source(),
				Question:   "Dismantle — choose an artifact you control to put the counters on",
				Cards:      mine,
				Min:        1,
				Max:        1,
				LiveZone:   game.ZoneBattlefield,
				ThenKey:    dismantleArtifactPicked,
				CarryNums:  []int{n},
				Asked:      game.NewAskedItem(item),
			})
			return nil
		},
	})
}

// dismantleArtifactPicked is the artifact choice; the kind of counter is asked next.
// An on-disk key: never renamed, never reused.
var dismantleArtifactPicked = effects.AskedPick("choose-cards/s82-old-d063-dismantle-artifact", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) != 1 || len(r.Nums) == 0 {
		return nil
	}
	return dismantleAskKind(ctx.Game, r.Chooser, r.Source, r.Picked[0], r.Nums[0])
})

func dismantleAskKind(g *game.Game, chooser, source, artifact uuid.UUID, n int) error {
	g.QueueOptionPickForEffect(game.OptionPickPrompt{
		Chooser:  chooser,
		Source:   source,
		Question: "Dismantle — put that many +1/+1 counters or charge counters on the artifact",
		Options: []game.ChoiceOption{
			{Label: "Put +1/+1 counters"},
			{Label: "Put charge counters"},
		},
		ThenKey: dismantleKindPicked,
		Carry:   []uuid.UUID{artifact},
		Nums:    []int{n},
	})
	return nil
}

// dismantleKindPicked puts the counters on the chosen artifact if it is still on
// the battlefield. An on-disk key: never renamed, never reused.
var dismantleKindPicked = game.RegisterOptionPickThen("option-pick/s82-old-d063-dismantle-kind", func(g *game.Game, r game.OptionPicked) error {
	if r.Option == nil || len(r.Carry) == 0 || len(r.Nums) == 0 || !effects.OnBattlefield(g, r.Carry[0]) {
		return nil
	}
	kind := game.CounterPlusOne
	if r.Index == 1 {
		kind = "charge"
	}
	return g.AddCounterForEffect(r.Carry[0], kind, r.Nums[0])
})
