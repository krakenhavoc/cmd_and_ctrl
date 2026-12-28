package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Zoraline, Cosmos Caller — Legendary Creature — Bat Cleric {1}{W}{B},
// 3/3 (Bloomburrow, #4467):
//
//	"Flying, vigilance
//	 Whenever a Bat you control attacks, you gain 1 life.
//	 Whenever Zoraline enters or attacks, you may pay {W}{B} and 2 life.
//	 When you do, return target nonland permanent card with mana value 3
//	 or less from your graveyard to the battlefield with a finality
//	 counter on it."
//
// Flying and vigilance are printed keywords. The Bat trigger fires once
// per attacking creature you control that is a Bat as it attacks, the
// word read through Zoraline's text (CR 612.2); Zoraline is a Bat
// herself.
//
// The enters-or-attacks trigger is Ripples of Undeath's offer of mana and
// life as one payment, not made to a player who can't pay 2 life (CR 119.4,
// 119.8). Paying creates a CR 603.12 reflexive trigger, Terra, Herald of
// Hope's shape, whose target is chosen as it goes on the stack (the ruling).
// Its body is Grim Reaper's Scythe's return with a finality counter, which
// the engine's CR 122.1h replacement then reads.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5a775f50-20f8-4a8f-868c-8907305bfad6",
		Name:            "Zoraline, Cosmos Caller",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "vigilance"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, zoralineBatAttacked, "Zoraline, Cosmos Caller — a Bat attacked: you gain 1 life", effects.Do(effects.GainLife{Amount: 1})),
			effects.WhenThisEntersOrAttacks("Zoraline, Cosmos Caller — you may pay {W}{B} and 2 life to return a nonland permanent card with mana value 3 or less", zoralineOffer),
		},
	})
}

// zoralineLife is the life half of the payment.
const zoralineLife = 2

// zoralineBatAttacked is "a Bat you control attacks".
func zoralineBatAttacked(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if !effects.AttackDeclaredByYou(ev, source.Controller) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsCreature() && c.HasSubtype(source.TextSubtype("Bat"))
}

// zoralineOffer asks for {W}{B} and 2 life.
func zoralineOffer(g *game.Game, item *game.StackItem) error {
	return effects.MayPay{
		Chooser:  item.Controller,
		Cost:     "{W}{B}",
		LifeCost: zoralineLife,
		Question: "Zoraline, Cosmos Caller — pay {W}{B} and 2 life to return a nonland permanent card with mana value 3 or less from your graveyard with a finality counter?",
		Then:     zoralinePaid,
	}.Apply(effects.NewContext(g, item))
}

// zoralinePaid is the paid half, keyed (#4264): the reflexive trigger is
// queued against the asking item.
var zoralinePaid = effects.MayPayLifeBranches("pay-unless/zoraline-cosmos-caller-paid-return",
	"pay-unless/zoraline-cosmos-caller-return", zoralineLife,
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		return effects.ReflexiveTrigger{
			Label: "Zoraline, Cosmos Caller — return target nonland permanent card with mana value 3 or less from your graveyard with a finality counter",
			Body:  zoralineReturnBody,
		}.Apply(ctx)
	})

// zoralineReturnBody is the reflexive trigger. An on-disk key: never
// renamed, never reused.
var zoralineReturnBody = game.ReflexiveBody("zoraline-cosmos-caller/return", effects.SimpleBody(effects.GrimReapersScytheReturn),
	effects.ConstTargets(func() *game.TargetSpec {
		return effects.TargetCardInGraveyard("target nonland permanent card with mana value 3 or less from your graveyard",
			effects.YouOwn(), effects.NonlandPermanentCard(), effects.ManaValueLE(3))
	}))
