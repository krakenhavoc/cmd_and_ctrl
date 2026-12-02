package cardssh

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shrouded Lore — Sorcery {B} (Time Spiral, #5595, S82 gap batch d084):
//
//	"Target opponent chooses a card in your graveyard. You may pay {B}. If you do,
//	 repeat this process, except that opponent can't choose a card already chosen
//	 for Shrouded Lore. Then put the last chosen card into your hand."
//
// A loop of two keyed prompts, each step queued by the answer to the one before
// (Forbidden Ritual's "repeat this process"): the opponent picks from YOUR
// graveyard (a choose_cards prompt whose chooser is not the owner), then you are
// offered {B}; a yes asks the opponent again over the cards not yet chosen, a no
// puts the last card chosen into your hand. The cards chosen so far ride the
// prompts as data, so a table waiting on either is a restore point. With no card
// left to choose the process ends there, and the last card chosen is taken: the
// {B} would buy nothing, so it is not asked. With an empty graveyard nothing is
// chosen and nothing is taken.
//
// No simplification.
func init() {
	shroudedLoreChosen = effects.AskedPick("choose-cards/s82-gap5-d084-shrouded-lore-chosen", func(ctx *effects.Context, r game.CardsChosen) error {
		if len(r.Carry) == 0 {
			return nil
		}
		opp, chosen := r.Carry[0], slices.Clone(r.Carry[1:])
		if len(r.Picked) > 0 {
			chosen = append(chosen, r.Picked[0])
		}
		if len(r.Picked) == 0 || !shroudedLoreHasMore(ctx, chosen) {
			return shroudedLoreTake(ctx, chosen)
		}
		return effects.MayPay{
			Chooser:  ctx.Controller(),
			Cost:     "{B}",
			Question: "Shrouded Lore — pay {B} to have your opponent choose another card?",
			Then:     shroudedLorePaid,
			Carry:    append([]uuid.UUID{opp}, chosen...),
		}.Apply(ctx)
	})
	shroudedLorePaid = effects.PayUnlessBranches("pay-unless/s82-gap5-d084-shrouded-lore-repeat",
		func(ctx *effects.Context, r game.PayUnlessAnswer) error {
			if len(r.Carry) == 0 {
				return nil
			}
			return shroudedLoreAsk(ctx, r.Carry[0], r.Carry[1:])
		},
		func(ctx *effects.Context, r game.PayUnlessAnswer) error {
			if len(r.Carry) == 0 {
				return nil
			}
			return shroudedLoreTake(ctx, r.Carry[1:])
		})
	effects.Register(effects.Spec{
		OracleID:     "f21bd7b6-a03f-402e-a2b1-899ccbd9f0cf",
		Name:         "Shrouded Lore",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetPlayer || !ctx.IsTargetLegal(item.Targets[0]) {
				return nil
			}
			return shroudedLoreAsk(ctx, item.Targets[0].ID, nil)
		},
	})
}

var (
	shroudedLoreChosen game.ChooseCardsThen
	shroudedLorePaid   game.PayUnlessElse
)

// shroudedLoreCandidates are the cards in the controller's graveyard not yet
// chosen.
func shroudedLoreCandidates(ctx *effects.Context, chosen []uuid.UUID) []uuid.UUID {
	return effects.GraveyardIDs(ctx.Game, ctx.Controller(), func(c game.Card) bool { return !slices.Contains(chosen, c.InstanceID) })
}

func shroudedLoreHasMore(ctx *effects.Context, chosen []uuid.UUID) bool {
	return len(shroudedLoreCandidates(ctx, chosen)) > 0
}

// shroudedLoreAsk is one turn of the process: `opp` chooses a card in the
// controller's graveyard that is not in `chosen`.
func shroudedLoreAsk(ctx *effects.Context, opp uuid.UUID, chosen []uuid.UUID) error {
	cands := shroudedLoreCandidates(ctx, chosen)
	if len(cands) == 0 {
		return shroudedLoreTake(ctx, chosen)
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    opp,
		FromPlayer: ctx.Controller(),
		Source:     ctx.Source(),
		Question:   "Shrouded Lore — choose a card in the graveyard",
		Cards:      cands,
		Min:        1,
		Max:        1,
		LiveZone:   game.ZoneGraveyard,
		Carry:      append([]uuid.UUID{opp}, chosen...),
		ThenKey:    shroudedLoreChosen,
		Asked:      game.NewAskedItem(ctx.Item),
	})
	return nil
}

// shroudedLoreTake is "put the last chosen card into your hand", if it is still
// in the graveyard (CR 400.7).
func shroudedLoreTake(ctx *effects.Context, chosen []uuid.UUID) error {
	if len(chosen) == 0 {
		return nil
	}
	last := chosen[len(chosen)-1]
	if !slices.Contains(shroudedLoreCandidates(ctx, nil), last) {
		return nil
	}
	return effects.ReturnFromGraveyard{Target: last, Dest: game.ZoneHand}.Apply(ctx)
}
