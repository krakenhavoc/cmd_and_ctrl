package cardsch

import (
	"fmt"
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Channel Harm — Instant {5}{W}:
//
//	"Prevent all damage that would be dealt to you and permanents you
//	 control this turn by sources you don't control. If damage is prevented
//	 this way, you may have Channel Harm deal that much damage to target
//	 creature."
//
// The shield is #2026's controller test ("sources you don't control"),
// read as each source would deal damage (CR 609.7b), protecting you and
// every permanent you control. The rest is its CR 615.5 additional
// effect, once per instance of damage with that instance's total ("that
// much"), and the "you may" is asked as the damage is prevented (#2040,
// ADR 0108 amendment of 2026-10-16): the rest of the damage instruction,
// and after combat damage the state-based actions, wait for the answer.
//
// The rulings: the target is chosen as the spell is cast and carried on
// the shield (Mod.To), and only whether it is still there is checked
// afterwards; it is not a redirection — Channel Harm is the source of the
// new damage, which is not combat damage; no damage prevented (damage that
// can't be, CR 615.12) is no question asked. Two Channel Harms aimed at
// each other's creatures ask back and forth until a player declines.
//
// No simplifications.
func init() {
	effects.Register(effects.Spec{
		OracleID:     ChannelHarmOracle,
		Name:         "Channel Harm",
		Purpose:      game.Purpose{Answers: game.AnswerPrevent | game.AnswerRemove, ShieldsController: true},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: effects.SourceShieldSpell(effects.PreventDamageFromSource{
			Protect: effects.ShieldYouAndPermanentsYouControl,
			Filter:  game.DamageSourceFilter{Controller: game.SourceControllerNotYou},
			Then:    channelHarmMayDealBody,
			Label:   "Channel Harm — prevent damage from sources you don't control",
		}.DealingTo(0)),
	})
}

const ChannelHarmOracle = "4b3d1cfb-9f1d-4e4e-a15a-2e248ff5bdfc"

// channelHarmMayDealBody is the additional effect: "you may have Channel
// Harm deal that much damage to target creature".
var channelHarmMayDealBody = game.DelayedBody("channel-harm/may-deal-that-much", channelHarmMayDeal)

func channelHarmMayDeal(g *game.Game, item *game.StackItem, p game.EffectParams) error {
	n := p.Amount
	if n <= 0 || len(item.Targets) != 1 {
		return nil
	}
	target := item.Targets[0].ID
	name := "the creature"
	if c, ok := g.LookupCardForEffect(target); ok && c.Name != "" {
		name = c.PublicName()
	}
	// Keyed (#4298): the target rides the prompt as its carried ID and the
	// damage as its word.
	return effects.MayChoice{
		Player:   item.Controller,
		Question: fmt.Sprintf("Channel Harm — deal %d damage to %s?", n, name),
		YesLabel: fmt.Sprintf("Deal %d damage", n),
		NoLabel:  "Don't",
		// The damage prevented was a Channel Harm's own: accepting
		// continues the loop the ruling describes, and declining ends
		// it. Bots read the hint (#2040).
		DeclineEndsLoop: channelHarmPreventedAChannelHarm(g, item),
		Then:            ChannelHarmDealAnswer,
		Carry:           []uuid.UUID{target},
		Word:            strconv.Itoa(n),
	}.Apply(effects.NewContext(g, item))
}

// channelHarmDealAnswer is "you may have Channel Harm deal that much damage
// to target creature": the creature must still be on the battlefield.
var ChannelHarmDealAnswer = effects.MayYes("confirm/channel-harm-deal", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	target := effects.CarryAt(r, 0)
	if !ctx.Game.Battlefield.Contains(target) {
		return nil
	}
	return ctx.Game.DealMarkedDamageForEffect(r.Source, nil, target, effects.WordInt(r), game.DamageMarks{})
})

// channelHarmPreventedAChannelHarm reports whether the damage this
// application prevented was dealt by a Channel Harm.
func channelHarmPreventedAChannelHarm(g *game.Game, item *game.StackItem) bool {
	if item.Trigger == nil {
		return false
	}
	c, ok := g.LookupCardForEffect(item.Trigger.Event.Source)
	return ok && c.OracleID == ChannelHarmOracle
}
