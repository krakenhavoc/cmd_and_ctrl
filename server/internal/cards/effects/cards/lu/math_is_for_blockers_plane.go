package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Math is for Blockers (Plane) — Plane — Secret Lair (Secret Lair planes, S82
// gap8 g003, #6479):
//
//	"Whenever a nontoken creature attacks, exile it. Return it to the battlefield
//	 under its owner's control tapped and attacking at the beginning of that
//	 player's next declare attackers step.
//	 Whenever chaos ensues, goad target creature. (Until your next turn, it
//	 attacks each combat if able and attacks a player other than you if able.)"
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The attack
// trigger fires once per nontoken creature declared as an attacker, whoever
// attacks. It exiles the creature (it leaves combat with it) and, once it is
// really in exile, schedules a delayed trigger (CR 603.7) for the beginning of
// the declare attackers step of its OWNER's next turn ("that player" is the
// owner, the last player named), about that exiled object (CR 400.7): a creature
// that left exile before then is not returned. Meandering Towershell's return:
// the owner controls it and chooses what it attacks (CR 508.4), it is never
// declared as an attacker, so it triggers no attack trigger (this plane's
// included), and with nothing to attack it enters tapped, not attacking
// (CR 508.4a). Planeswalking away from the plane changes nothing about a
// return already scheduled. The chaos ability goads the target for the planar
// controller.
//
// No simplification.
func init() {
	const name = "Math is for Blockers (Plane)"
	effects.Register(effects.Spec{
		OracleID:     "22463f1b-4331-4200-bf11-49a5a2cdc9b3",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventAttack || ev.CardID == uuid.Nil {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.IsCreature() && !c.IsToken()
			}, name+" — exile it; return it to the battlefield under its owner's control tapped and attacking at the beginning of its owner's next declare attackers step",
				// A Do of ExileAttackerReturnAtOwnersAttack, which declares
				// its footprint (#8089), with the same label and slot; the
				// tail and the delayed body keep their keys.
				effects.Do(effects.ExileAttackerReturnAtOwnersAttack{})),
			effects.Targeting(effects.WheneverChaosEnsues(name+" — goad target creature", effects.GoadTheFirstTarget),
				effects.TargetCreature("target creature")),
		},
	})
}
