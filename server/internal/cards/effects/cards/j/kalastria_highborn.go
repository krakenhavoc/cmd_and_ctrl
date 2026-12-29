package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kalastria Highborn — Creature — Vampire Shaman {B}{B}, 2/2 (Foundations,
// #4465):
//
//	"Whenever this creature or another Vampire you control dies, you may
//	 pay {B}. If you do, target player loses 2 life and you gain 2 life."
//
// One trigger per Vampire that dies (the ruling), each choosing its
// target player as it goes on the stack. The {B} is paid on resolution
// (MayPay, registered branch), and the whole ability does nothing when the
// target is no longer legal (CR 608.2b): the pay prompt is never asked, so
// the controller gains nothing. "Vampire" is read as the creature last
// existed on the battlefield (CR 603.10a, leftAsSubtype), so a changeling
// or a creature a lord made a Vampire counts.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "77e319da-d782-4258-bf0e-626755e5adc9",
		Name:         "Kalastria Highborn",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches:    []game.EventKind{game.EventLTB},
			LeaveWatch: game.LeaveWatch{Creature: true},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				dead, ok := effects.DiedCreature(ev, g)
				if !ok || effects.LeftUnderControlOf(ev, dead) != source.Controller {
					return false
				}
				return ev.CardID == source.InstanceID || effects.LeftAsSubtype(ev, dead, source.TextSubtype("Vampire"))
			},
			Targets: effects.TargetPlayer("target player"),
			Key:     "Kalastria Highborn — you may pay {B}: target player loses 2 life and you gain 2 life",
			Purpose: game.Purpose{DeathPayoff: true},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if len(ctx.LegalTargets()) == 0 {
					return nil
				}
				return effects.MayPay{
					Chooser:  item.Controller,
					Cost:     "{B}",
					Question: "Kalastria Highborn — pay {B}? If you do, target player loses 2 life and you gain 2 life.",
					Then:     kalastriaHighbornPaid,
				}.Apply(ctx)
			},
		}},
	})
}

// kalastriaHighbornPaid is the "if you do" half: the target loses 2 life
// and the controller gains 2. An on-disk key: never renamed, never reused.
var kalastriaHighbornPaid = effects.PayUnlessBranches("pay-unless/kalastria-highborn-drain",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		return effects.Do(effects.TargetPlayerLosesLife{N: 2}, effects.GainLife{Amount: 2})(ctx.Game, ctx.Item)
	}, nil)
