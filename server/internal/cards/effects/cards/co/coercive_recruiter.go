package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Coercive Recruiter — Creature — Orc Pirate {4}{R}, 4/3 (issue
// #1112):
//
//	"Whenever this creature or another Pirate you control enters,
//	 gain control of target creature until end of turn. Untap that
//	 creature. Until end of turn, it gains haste and becomes a Pirate
//	 in addition to its other types."
//
// A repeatable Act of Treason that a Pirate deck sets off with its
// own creature spells, plus a coat of paint the theft leaves behind
// so the stolen creature can crew, fits an "attacks with a Pirate"
// payoff, or count for a Pirate tribal effect for the rest of the
// turn.
//
// The trigger condition is "this creature or another Pirate you
// control enters": EnteredUnderYourControl (Corsair Captain's helper,
// #236) with `another` false, taking the Recruiter's own entry whatever
// it is (a Croaking Counterpart copy is a Frog and no Pirate, #9117)
// and any other permanent that is a Pirate.
//
// The four printed sentences are Act of Treason's three primitives
// (#756) plus one more:
//
//   - GainControl, until end of turn (CR 613.1b) — reverts itself at
//     cleanup, no bookkeeping needed.
//   - UntapTarget — the creature you take is usually tapped.
//   - GrantKeywordUntilEOT{"haste"} — CR 302.6 would otherwise make
//     the theft useless for an immediate attack.
//   - "becomes a Pirate in addition to its other types" is a layer 4
//     type add, snapshotted to the stolen creature's own instance and
//     entry stamp exactly as BecomeCreatureUntilEOT pins a Vehicle
//     (CR 400.7, CR 611.2c) — an `addSubtypes` record rather than
//     BecomeCreatureUntilEOT itself, because that constructor's
//     empty-Types default adds Artifact and Creature, which this
//     card does not print.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ad33530c-a8df-4c1c-a863-501e583290b6",
		Name:         "Coercive Recruiter",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #7317: each Pirate that enters is another theft.
			effects.CreatureEnterPaying(effects.TriggerWithPurpose(effects.Targeting(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				return ok && (c.InstanceID == source.InstanceID || effects.IsPirate(game.ThroughTextOf(source, c)))
			}, "Coercive Recruiter — gain control of target creature until end of turn",
				coerciveRecruiterEffect), effects.TargetCreature("target creature")), effects.ForTargets(effects.ThreatensTarget(0))),
				game.CreatureEnterPayoff{CreatureSubtype: "Pirate"}),
		},
	})
}

// coerciveRecruiterEffect is the resolution body: steal, untap, grant
// haste, grant the Pirate type — in printed order.
//
// Caller holds g.mu.
func coerciveRecruiterEffect(g *game.Game, item *game.StackItem) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
		return nil
	}
	ctx := effects.NewContext(g, item)
	return effects.Msc13ThreatenAndPaint(ctx, item.Targets[0].ID, "Coercive Recruiter", ctx.TextSubtype("Pirate"))
}
