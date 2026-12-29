package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Agyrem — Plane — Ravnica (Planechase Anthology, S82 gap7, #6479):
//
//	"Whenever a white creature dies, return it to the battlefield under its
//	 owner's control at the beginning of the next end step.
//	 Whenever a nonwhite creature dies, return it to its owner's hand at the
//	 beginning of the next end step.
//	 Whenever chaos ensues, creatures can't attack you until a player
//	 planeswalks."
//
// A plane (ADR 0216 §6). Each death ability is a plane trigger over any
// creature that died, judged on the colors and types the creature last had on
// the battlefield (CR 603.10a), that schedules one delayed trigger naming the
// card as it sits in the graveyard now (its object epoch, CR 400.7): if the
// card has left the graveyard by the end step, or is a token, nothing returns.
// The scheduling is effects.ScheduleForTheDeadCard, whose footprint lets a
// wipe's batch of them go on with no order prompt (#8089). The delayed
// returns declare theirs too (game.FootprintReturnFromGraveyard and
// game.FootprintReturnToHandTargets), so the end step's batch of them
// goes on with no prompt unless a returning card brings something.
// The chaos ability (CR 311.7) writes a "can't attack the planar controller"
// restriction onto every other player's creatures that ends when the plane is
// planeswalked away from, which is the next planeswalk (CR 901.11).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "38f84e55-049c-441e-b4e2-1e207ab5dbe5",
		Name:         "Agyrem",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventLTB, agyremCreatureDied(true), "Agyrem — return the white creature to the battlefield at the beginning of the next end step",
				effects.Do(effects.ScheduleForTheDeadCard{Label: "Agyrem — return the white creature to the battlefield", Body: AgyremReturnToBattlefieldBody})),
			effects.WatchingCreaturesLeave(effects.On(game.EventLTB, agyremCreatureDied(false), "Agyrem — return the nonwhite creature to its owner's hand at the beginning of the next end step",
				effects.Do(effects.ScheduleForTheDeadCard{Label: "Agyrem — return the nonwhite creature to its owner's hand", Body: AgyremReturnToHandBody}))),
			effects.WheneverChaosEnsues("Agyrem — creatures can't attack you until a player planeswalks",
				func(g *game.Game, item *game.StackItem) error {
					g.GrantCreaturesCantAttackYouUntilPlaneswalkForEffect(item.Controller, item.SourceCardID,
						"Agyrem — creatures can't attack its planar controller until a player planeswalks")
					return nil
				}),
		},
	})
}

// agyremCreatureDied is "a white creature dies" (white true) or "a nonwhite
// creature dies", read as the creature last existed (CR 603.10a).
func agyremCreatureDied(white bool) effects.When {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		dead, ok := effects.DiedCreature(ev, g)
		return ok && effects.LeftAsColor(ev, dead, source.TextColor("W")) == white
	}
}

var (
	AgyremReturnToBattlefieldBody = game.DelayedBody("agyrem/return-to-the-battlefield", func(g *game.Game, _ *game.StackItem, p game.EffectParams) error {
		if !agyremStillThere(g, p) {
			return nil
		}
		_, err := g.ReturnFromGraveyardWithCountersForEffect(p.Object.ID, uuid.Nil, false, nil)
		return effects.NothingIfGone(err)
	}).FootprintOfObject(game.FootprintStep{Kind: game.FootprintReturnFromGraveyard}) // #8089
	AgyremReturnToHandBody = game.DelayedBody("agyrem/return-to-hand", func(g *game.Game, _ *game.StackItem, p game.EffectParams) error {
		if !agyremStillThere(g, p) {
			return nil
		}
		return effects.NothingIfGone(g.ReturnFromGraveyardForEffect(p.Object.ID, game.ZoneHand))
	}).FootprintOfObject(game.FootprintStep{Kind: game.FootprintReturnToHandTargets}) // #8089
)

// agyremStillThere is the same card object, in a graveyard.
func agyremStillThere(g *game.Game, p game.EffectParams) bool {
	c, ok := g.LookupCardForEffect(p.Object.ID)
	if !ok || c.ObjectEpoch != p.Object.Epoch {
		return false
	}
	z := g.FindCardZoneForEffect(p.Object.ID)
	return z != nil && z.Kind == game.ZoneGraveyard
}
