package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Doctor's Childhood Barn — Plane — Gallifrey (Doctor Who, S82 #5473):
//
//	"Creatures enter tapped.
//	 Whenever chaos ensues, for each opponent, choose up to one target
//	 nonland permanent that opponent controls. Untap those permanents. They
//	 phase out. They can't phase in for as long as The Doctor's Childhood
//	 Barn remains face up. When a player planeswalks, those permanents
//	 phase in."
//
// A plane (ADR 0216 §6). "Creatures enter tapped" is False Floor's
// replacement, read from the command zone (CR 901.7): every creature,
// whoever controls it. The chaos ability takes up to one target per
// opponent (PerOpponentClauses, each bound to its opponent), untaps them
// all, then phases them out with whatever is attached (CR 702.26g). The
// bar (game.CantPhaseInWhilePlaneFaceUpForEffect) keeps them out through
// every untap step while this plane is face up as the same object; once
// it is planeswalked away from it is a new object (CR 901.7a) and the bar
// is over. "When a player planeswalks, those permanents phase in" is a
// delayed triggered ability the resolution creates (CR 603.7), waiting on
// anyone's planeswalk and firing once; as it resolves each permanent
// still phased out as the same object phases in (CR 702.26d).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2a21b90a-7ea7-4090-82ec-359ba8ba1aad",
		Name:         "The Doctor's Childhood Barn",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.S82SNC22CreaturesEnterTapped("The Doctor's Childhood Barn: creatures enter tapped"),
		},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverChaosEnsues("The Doctor's Childhood Barn — for each opponent, untap up to one target nonland permanent they control and phase it out until a player planeswalks",
				theDoctorsChildhoodBarnChaos),
				effects.PerOpponentClauses(game.MaxPlayers-1, "nonland permanent", effects.Nonland())),
		},
	})
}

const theDoctorsChildhoodBarnPhaseInLabel = "The Doctor's Childhood Barn — those permanents phase in"

// theDoctorsChildhoodBarnPhaseInBody is the delayed trigger's body: each
// permanent its Params name phases in if it is still phased out as that
// object. An on-disk key: never renamed, never reused.
var theDoctorsChildhoodBarnPhaseInBody = game.DelayedBody("the-doctors-childhood-barn/those-permanents-phase-in", func(g *game.Game, _ *game.StackItem, p game.EffectParams) error {
	var ids []game.ObjectRef
	for _, c := range g.PhasedOutCardsForEffect() {
		for _, o := range p.Objects {
			if c.InstanceID == o.ID && c.ObjectEpoch == o.Epoch {
				ids = append(ids, o)
			}
		}
	}
	for _, o := range ids {
		g.PhaseInForEffect(o.ID)
	}
	return nil
})

// theDoctorsChildhoodBarnPlaneswalked is the delayed trigger's event: any
// player planeswalked (CR 901.11).
var theDoctorsChildhoodBarnPlaneswalked = game.DelayedCondition("the-doctors-childhood-barn/a-player-planeswalks", func(ev game.Event, _ *game.DelayedTrigger, _ *game.Game, _ game.EffectParams) bool {
	return ev.Kind == game.EventPlaneswalkTo
})

func theDoctorsChildhoodBarnChaos(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	var ids []game.ObjectRef
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if err := (effects.UntapTarget{Target: t.ID}).Apply(ctx); err != nil {
			return err
		}
		if c, ok := g.LookupCardForEffect(t.ID); ok {
			ids = append(ids, game.ObjectRef{ID: c.InstanceID, Epoch: c.ObjectEpoch})
		}
	}
	if len(ids) == 0 {
		return nil
	}
	all := make([]uuid.UUID, 0, len(ids))
	for _, o := range ids {
		all = append(all, o.ID)
	}
	if err := g.PhaseOutForEffect(item.SourceCardID, all...); err != nil {
		return err
	}
	var out []game.ObjectRef
	for _, o := range ids {
		if g.IsPhasedOutForEffect(o.ID) {
			out = append(out, o)
		}
	}
	if len(out) == 0 {
		return nil
	}
	for _, o := range out {
		g.CantPhaseInWhilePlaneFaceUpForEffect(item.SourceCardID, o.ID)
	}
	d := game.IndefiniteDuration()
	g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
		Controller:   item.Controller,
		SourceCardID: item.SourceCardID,
		Label:        theDoctorsChildhoodBarnPhaseInLabel,
		On:           []game.EventKind{game.EventPlaneswalkTo},
		Condition:    theDoctorsChildhoodBarnPlaneswalked,
		Body:         theDoctorsChildhoodBarnPhaseInBody,
		Params:       game.EffectParams{Objects: out},
		Duration:     &d,
	})
	return nil
}
