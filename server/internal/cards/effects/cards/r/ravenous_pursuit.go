package cardsr

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ravenous Pursuit — Sorcery {1}{G} (Alchemy: Innistrad: Midnight Hunt;
// S82 GAP7 batch f126, #6479):
//
//	"Target creature you control deals damage equal to its power to target
//	 creature you don't control. Choose a creature card in your hand. It
//	 perpetually gets +X/+X, where X is the amount of excess damage dealt
//	 this way."
//
// Windswift Slice's one-sided bite (slot 0 deals, slot 1 takes; nothing is
// dealt unless both picks are still legal, CR 608.2b) with the excess read
// as it reads it (CR 120.10): the damage that landed minus the damage the
// creature still needed to die, floored at zero, read after the damage.
// The creature card is chosen as the spell resolves, from the creature
// cards then in hand, and gets +X/+X perpetually (S7-04) only when X is
// above zero.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c28ffe4e-671d-41f0-b1cf-f3c8e5ac4c03",
		Name:         "Ravenous Pursuit",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets: effects.Clauses(
			effects.TargetCreature("target creature you control", effects.YouControl()),
			effects.TargetCreature("target creature you don't control", effects.OpponentControls()),
		),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			biter, ok := ctx.ClauseTarget(0)
			if !ok || biter.Kind != game.TargetCard {
				return nil
			}
			victim, ok := ctx.ClauseTarget(1)
			if !ok || victim.Kind != game.TargetCard {
				return nil
			}
			b, ok := ctx.Game.LookupCardForEffect(biter.ID)
			if !ok {
				return nil
			}
			v, ok := ctx.Game.LookupCardForEffect(victim.ID)
			if !ok {
				return nil
			}
			excess := 0
			if amount := b.CurrentPower(); amount > 0 {
				lethal := max(v.CurrentToughness()-v.DamageMarked, 0)
				cursor := effects.B25LastEventSeq(ctx.Game)
				if err := (effects.DealDamage{Source: biter.ID, Target: victim.ID, Amount: amount}).Apply(ctx); err != nil {
					return err
				}
				excess = max(effects.B27DamageDealtToAfter(ctx.Game, biter.ID, victim.ID, cursor)-lethal, 0)
			}
			return ravenousPursuitChoose(ctx.Game, item, excess)
		},
	})
}

// ravenousPursuitChoose is "Choose a creature card in your hand. It
// perpetually gets +X/+X": the card is picked even when X is 0 (the choice
// is part of the spell), and gets nothing then.
func ravenousPursuitChoose(g *game.Game, item *game.StackItem, x int) error {
	var ids []uuid.UUID
	if p := g.PlayerByIDForEffect(item.Controller); p != nil && p.Hand != nil {
		for _, c := range p.Hand.Cards {
			if c.IsCreature() {
				ids = append(ids, c.InstanceID)
			}
		}
	}
	if len(ids) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    item.Controller,
		FromPlayer: item.Controller,
		Source:     item.SourceCardID,
		Question:   "Ravenous Pursuit — choose a creature card in your hand; it perpetually gets +X/+X",
		Cards:      ids,
		Min:        1,
		Max:        1,
		ThenKey:    ravenousPursuitPick,
		LiveZone:   game.ZoneHand,
		CarryWord:  strconv.Itoa(x),
	})
	return nil
}

// ravenousPursuitPick is "It perpetually gets +X/+X", told the chosen card
// and X (the prompt's word). An on-disk key.
var ravenousPursuitPick = game.RegisterChooseCardsThen("choose-cards/gap7-f126-ravenous-pursuit", func(g *game.Game, r game.CardsChosen) error {
	x, _ := strconv.Atoi(r.Word)
	if x <= 0 || len(r.Picked) == 0 {
		return nil
	}
	return g.PerpetuallyModifyForEffect(r.Picked[0], "Ravenous Pursuit", game.ModifyPTMod(x, x))
})
