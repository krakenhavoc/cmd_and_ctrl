package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Starlight Spectacular — Enchantment {2}{W}{W} (Unfinity, S82 gap batch f049,
// #6479):
//
//	"Parade! — At the beginning of combat on your turn, choose creatures you
//	 control one at a time until each creature you control has been chosen.
//	 Each of those creatures gets +1/+1 until end of turn for each creature
//	 chosen before it. (Places everyone! The first creature in line gets
//	 +0/+0.)"
//
// The controller picks one creature at a time from those not yet chosen, the
// prompt asked again with one fewer until none is left (a last creature is
// not asked about: it has only one choice). The creature chosen k-th (the
// first being 0th) gets +k/+k until end of turn, and the number already
// chosen rides the prompt (CarryNums). The creatures are those the controller
// has as the trigger resolves (CR 608.2c).
//
// No simplification.
func init() {
	registerStarlightPick()
	effects.Register(effects.Spec{
		OracleID:     "5c4e9401-537c-4bf6-bd07-d2abc43612c9",
		Name:         "Starlight Spectacular",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		Triggered: []game.TriggeredAbility{
			effects.AtBeginningOfYourCombat("Starlight Spectacular — Parade! Choose creatures you control one at a time; each gets +1/+1 for each creature chosen before it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var mine []uuid.UUID
					for _, c := range g.Battlefield.Cards {
						if c.Controller == ctx.Controller() && c.IsCreature() {
							mine = append(mine, c.InstanceID)
						}
					}
					return starlightAsk(ctx, mine, 0)
				}),
		},
	})
}

// starlightAsk asks which of `left` is next in the line, or, with one left,
// puts it last without asking. `chosen` creatures are already in line.
func starlightAsk(ctx *effects.Context, left []uuid.UUID, chosen int) error {
	switch len(left) {
	case 0:
		return nil
	case 1:
		return starlightBoost(ctx, left[0], chosen)
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    ctx.Controller(),
		FromPlayer: ctx.Controller(),
		Source:     ctx.Source(),
		Question:   "Starlight Spectacular — choose the next creature in line",
		Cards:      left,
		Min:        1,
		Max:        1,
		ThenKey:    starlightPick,
		CarryNums:  []int{chosen},
		LiveZone:   game.ZoneBattlefield,
		Asked:      game.NewAskedItem(ctx.Item),
	})
	return nil
}

// starlightBoost gives the creature +k/+k until end of turn.
func starlightBoost(ctx *effects.Context, id uuid.UUID, k int) error {
	if k <= 0 || !effects.OnBattlefield(ctx.Game, id) {
		return nil
	}
	return effects.BoostUntilEOT{Target: id, Power: k, Toughness: k, Label: "Starlight Spectacular — +1/+1 for each creature chosen before it"}.Apply(ctx.AsGroupMember())
}

// starlightPick is one creature's turn in line: it gets its boost and the rest
// are asked again. An on-disk key. Registered in init, since its body asks again
// through starlightAsk, which names it.
var starlightPick game.ChooseCardsThen

func registerStarlightPick() {
	starlightPick = effects.AskedPick("choose-cards/starlight-spectacular-pick", func(ctx *effects.Context, r game.CardsChosen) error {
		if len(r.Picked) == 0 || len(r.Nums) == 0 {
			return nil
		}
		pick, k := r.Picked[0], r.Nums[0]
		if err := starlightBoost(ctx, pick, k); err != nil {
			return err
		}
		var left []uuid.UUID
		for _, id := range r.Candidates {
			if id != pick {
				left = append(left, id)
			}
		}
		return starlightAsk(ctx, left, k+1)
	})
}
