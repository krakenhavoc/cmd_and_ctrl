package cardsb

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Battle Myrsphere — Artifact Creature — Phyrexian Myr {7}, 4/7 (Unknown Event,
// S82 gap batch f052, #6479):
//
//	"When Battle Myrsphere enters the battlefield, reveal cards from the top of
//	 your library until you reveal a battle card. Put it onto the battlefield, and
//	 the rest on the bottom of your library in a random order.
//	 Whenever Battle Myrsphere attacks, you may tap X untapped battles you
//	 control (so they're oriented like a regular Magic card). If you do, Battle
//	 Myrsphere gets +X/+0 until end of turn and deals X damage to the player or
//	 permanent."
//
// The enter trigger is RevealUntilThenPutOntoBattlefield matching a battle card
// (CR 310): the hit enters and the rest go to the
// bottom in a random order, and a battle that enters is protected as any
// battle's entry says. The attack trigger is Myr Battlesphere's: the controller
// picks any number of their untapped battles (none is allowed), each still an
// untapped battle they control as it is tapped, X is how many were tapped, and
// if X is at least 1 the Myrsphere gets +X/+0 and deals X damage to what it is
// attacking: the player, or the planeswalker or battle (CR 508.1b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d058d075-9b5e-4ff5-b95f-cc8ab315d90d",
		Name:         "Battle Myrsphere",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Battle Myrsphere — reveal cards until you reveal a battle card; put it onto the battlefield and the rest on the bottom in a random order",
				func(g *game.Game, item *game.StackItem) error {
					return effects.RevealUntilThenPutOntoBattlefield{
						Match:  func(c game.Card) bool { return c.IsBattle() },
						Reason: "Battle Myrsphere — reveal until a battle card",
					}.Apply(effects.NewContext(g, item))
				}),
			effects.AboutEventTarget(effects.WheneverThisAttacks("Battle Myrsphere — you may tap X untapped battles you control", battleMyrsphereAttack)),
		},
	})
}

// battleMyrsphereAttack offers the controller's untapped battles.
func battleMyrsphereAttack(g *game.Game, item *game.StackItem) error {
	var battles []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == item.Controller && c.IsBattle() && !c.Tapped {
			battles = append(battles, c.InstanceID)
		}
	}
	if len(battles) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Battle Myrsphere — tap X untapped battles you control",
		Cards:    battles,
		Min:      0,
		Max:      0, // "any number"
		LiveZone: game.ZoneBattlefield,
		ThenKey:  battleMyrspherePick,
		Asked:    game.NewAskedItem(item),
		Carry:    effects.NewContext(g, item).CarryEventTarget(),
	})
	return nil
}

// battleMyrspherePick is the battles chosen to tap, keyed: the trigger item
// rides the prompt as data, so the Context reads what is attacked. An on-disk
// key.
var battleMyrspherePick = effects.AskedPick("choose-cards/battle-myrsphere-tap", func(ctx *effects.Context, r game.CardsChosen) error {
	g, item := ctx.Game, ctx.Item
	x := 0
	for _, id := range r.Picked {
		c, ok := g.LookupCardForEffect(id)
		if !ok || c.Tapped || !c.IsBattle() || c.Controller != item.Controller {
			continue
		}
		if err := (effects.TapTarget{Target: id}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
		x++
	}
	if x == 0 {
		return nil
	}
	if err := (effects.BoostUntilEOT{Target: item.SourceCardID, Power: x, Label: "Battle Myrsphere — +X/+0"}).Apply(ctx); err != nil {
		return err
	}
	attacked := ctx.CarriedEventTarget(r.Carry)
	if g.PlayerByIDForEffect(attacked) == nil && !effects.OnBattlefield(g, attacked) {
		return nil
	}
	return effects.DealDamage{Source: item.SourceCardID, Target: attacked, Amount: x}.Apply(ctx)
})
