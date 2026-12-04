package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// My Will Is Irresistible — Scheme (Duskmourn Commander, GAP7 batch f216,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, choose up to three nonland
//	 permanents you don't control. Target opponent chooses one of those
//	 permanents. You gain control of the rest."
//
// The opponent is targeted as the trigger goes on the stack (CR 603.3d).
// As it resolves the archenemy chooses up to three nonland permanents they
// don't control (any player's, not only the target's), then the targeted
// opponent chooses one of them, and the archenemy gains control of the
// others for good (CR 611.2a: no duration is stated).
//
// No simplification.
func init() {
	const name = "My Will Is Irresistible"
	effects.Register(effects.Spec{
		OracleID:     "f6ea0eaf-c631-43fb-b214-e3de3b6995d6",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenYouSetThisSchemeInMotion(name+" — choose up to three nonland permanents you don't control; target opponent chooses one; you gain control of the rest",
				func(g *game.Game, item *game.StackItem) error {
					if effects.OpponentTarget(effects.NewContext(g, item)) == uuid.Nil {
						return nil
					}
					var theirs []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller != item.Controller && !c.IsLand() {
							theirs = append(theirs, c.InstanceID)
						}
					}
					if len(theirs) == 0 {
						return nil
					}
					g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
						Chooser:  item.Controller,
						Source:   item.SourceCardID,
						Question: name + " — choose up to three nonland permanents you don't control",
						Cards:    theirs,
						Min:      0,
						Max:      3,
						LiveZone: game.ZoneBattlefield,
						AnyOwner: true,
						ThenKey:  myWillIsIrresistibleChosen,
						Asked:    game.NewAskedItem(item),
					})
					return nil
				}),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}

// myWillIsIrresistibleChosen hands the archenemy's picks to the targeted
// opponent. An on-disk key: never renamed, never reused.
var myWillIsIrresistibleChosen = effects.AskedPick("choose-cards/my-will-is-irresistible-archenemy", func(ctx *effects.Context, r game.CardsChosen) error {
	opp := effects.OpponentTarget(ctx)
	if len(r.Picked) == 0 || opp == uuid.Nil {
		return nil
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  opp,
		Source:   ctx.Source(),
		Question: "My Will Is Irresistible — choose one of these permanents; the archenemy gains control of the rest",
		Cards:    r.Picked,
		Min:      1,
		Max:      1,
		LiveZone: game.ZoneBattlefield,
		AnyOwner: true,
		ThenKey:  myWillIsIrresistibleSpared,
		Carry:    r.Picked,
		Asked:    game.NewAskedItem(ctx.Item),
	})
	return nil
})

// myWillIsIrresistibleSpared gives the archenemy control of every chosen
// permanent but the one the opponent kept. An on-disk key: never renamed,
// never reused.
var myWillIsIrresistibleSpared = effects.AskedPick("choose-cards/my-will-is-irresistible-opponent", func(ctx *effects.Context, r game.CardsChosen) error {
	if !r.Answered || len(r.Picked) == 0 {
		return nil
	}
	for _, id := range r.Carry {
		if id == r.Picked[0] {
			continue
		}
		ctx.Game.GainControlForEffect(ctx.Source(), id, ctx.Controller(), game.IndefiniteDuration(),
			"My Will Is Irresistible — gain control")
	}
	return nil
})
