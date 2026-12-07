package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_07_helpers.go — the card shapes of GAP8 seam S8-07, Planechase
// slice 6 (#6479): the engine half is game/planechase_slice6.go.

// DurationUntilAPlayerPlaneswalks is "until a player planeswalks" (CR
// 901.11): over as the next player planeswalks, whoever it is.
func DurationUntilAPlayerPlaneswalks() game.Duration {
	return game.UntilAPlayerPlaneswalksDuration()
}

// WheneverAPlayerTapsAPermanentForMana is "Whenever a player taps a
// permanent for mana, that player adds …" (Eloren Wilds): Mana Flare's
// symmetric global over every permanent, not lands alone. Every
// production the engine reports is a permanent tapped for mana.
func WheneverAPlayerTapsAPermanentForMana(
	label string,
	produced func(prod game.ManaProduced, source *game.Card, g *game.Game) string,
) game.ManaTrigger {
	return game.ManaTrigger{
		Label:     label,
		AppliesTo: func(game.ManaProduced, *game.Card, *game.Game) bool { return true },
		Produced:  produced,
	}
}

// PlaneswalkedToThisPlaneThisTurn reports whether `you` planeswalked to the
// planar card `plane` this turn (Unyaro's "if you planeswalked to Unyaro
// this turn"), read off the turn's EventPlaneswalkTo events. The starting
// plane is not planeswalked to (CR 901.5), and the card must be face up.
func PlaneswalkedToThisPlaneThisTurn(g *game.Game, you, plane uuid.UUID) bool {
	if _, ok := g.FaceUpPlanarCardForEffect(plane); !ok {
		return false
	}
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind == game.EventPlaneswalkTo && ev.Actor == you && ev.CardID == plane {
			return true
		}
	}
	return false
}

// AtYourEndStepIfYouPlaneswalkedHereThisTurn is "At the beginning of your
// end step, if you planeswalked to ~ this turn, <effect>" (Unyaro): an
// intervening if (CR 603.4), checked as the end step begins and again as
// the ability resolves.
func AtYourEndStepIfYouPlaneswalkedHereThisTurn(label string, effect Effect) game.TriggeredAbility {
	return InterveningIf(CondBoard{Name: "you planeswalked to this plane this turn", Test: func(ctx *Context) bool {
		return PlaneswalkedToThisPlaneThisTurn(ctx.Game, ctx.Controller(), ctx.Source())
	}}, On(game.EventBeginEndStep, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return ByYou(ev, source, lki, g) && PlaneswalkedToThisPlaneThisTurn(g, source.Controller, source.InstanceID)
	}, label, effect))
}

// RevealUntilAPlaneChaosEnsuesOnItThenBottom is "reveal cards from the top
// of your planar deck until you reveal a plane card. Chaos ensues on that
// plane. Then put all cards revealed this way on the bottom of your planar
// deck in any order." (The Fertile Lands of Saulvinia): the revealed
// plane's chaos ability triggers where it sits (CR 311.7's last case), and
// it goes on the stack once this ability has finished resolving.
func RevealUntilAPlaneChaosEnsuesOnItThenBottom(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	me := ctx.Controller()
	revealed := ctx.Game.RevealPlanarCardsUntilPlanesForEffect(me, 1)
	for _, c := range RevealedPlanes(ctx.Game, revealed) {
		ctx.Game.ChaosEnsuesForPlanarCardForEffect(me, ctx.Source(), c.InstanceID)
	}
	ctx.Game.PutRevealedPlanarCardsOnBottomForEffect(me, revealed)
	return nil
}

// RevealTopPlanarCardsEachChaosTriggersThenBottom is "reveal the top N cards
// of your planar deck. Each of the revealed cards' chaos abilities triggers.
// Then put the revealed cards on the bottom of your planar deck in any
// order." (Pools of Becoming, N 3). A phenomenon has no chaos ability.
func RevealTopPlanarCardsEachChaosTriggersThenBottom(n int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		me := ctx.Controller()
		revealed := ctx.Game.RevealTopPlanarCardsForEffect(me, n)
		for _, c := range RevealedPlanes(ctx.Game, revealed) {
			ctx.Game.ChaosEnsuesForPlanarCardForEffect(me, ctx.Source(), c.InstanceID)
		}
		ctx.Game.PutRevealedPlanarCardsOnBottomForEffect(me, revealed)
		return nil
	}
}
