package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Victimize — Sorcery {2}{B} (EDHREC rank 128):
//
//	"Choose two target creature cards in your graveyard. Sacrifice a
//	 creature. If you do, return the chosen cards to the battlefield
//	 tapped."
//
// Two-for-one reanimation off a spare body. The two targets are one
// clause with a count of exactly two (CR 601.2c — the spell cannot
// be cast with one creature card in the graveyard), answered by two
// clicks in the zone browser, and each is re-checked at resolution
// so a target exiled in response is skipped while the other still
// returns (CR 608.2b — "does as much as it can").
//
// The sacrifice is part of the EFFECT, not a cost (#2863, ADR 0013
// amendment of 2026-10-09). It is a one-seat sacrifice run
// (PlayerSacrificesThenKeyedForEffect, ADR 0013 §5x): the caster picks a
// creature as the spell resolves, and "if you do" is the run's answer
// for the caster, read once the creature has really left the
// battlefield. So the spell can be cast with no creature at all (it
// then does nothing), the creature's death triggers go on the stack
// AFTER Victimize has resolved, and a countered Victimize costs no
// creature. The sacrificed creature can never be one of the two
// cards returned: the targets were chosen at cast, before it died.
//
// The two creatures enter together and tapped (#1867): one entry, so
// each sees the other enter (CR 603.6a), with the tapped clause on the
// entry event rather than a tap a beat later.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "240e85d3-e495-4877-8609-4b4056c402f7",
		Name:         "Victimize",
		Completeness: effects.CompletenessFull,
		// #8543: two returns, tapped, for one creature sacrificed as it
		// resolves.
		Purpose: effects.ForTargets(effects.ReanimatesUnder(0, game.ReturnTerms{Cards: 2, SacrificesCreature: true, Tapped: true})),
		Targets: effects.TargetCardInGraveyard("two target creature cards in your graveyard",
			effects.Creature(), effects.YouOwn()).WithCount(2, 2),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return ctx.SacrificeThen(ctx.Controller(),
				effects.SacrificeSpec("a creature", effects.Creature()),
				"Victimize — sacrifice a creature",
				1, VictimizeReturn, ctx.Controller())
		},
	})
}

// victimizeReturn is "if you do, return the two targeted creature cards to
// the battlefield tapped" once the creature has really been sacrificed,
// keyed (#4290): the item's targets ride the run as the asking item, and
// are re-checked now.
var VictimizeReturn = effects.RunThen("prompt-run/victimize-return", func(ctx *effects.Context, r game.RunDone) error {
	if len(r.Carry) == 0 || !r.Sacrifices().Sacrificed(r.Carry[0]) {
		return nil
	}
	return effects.ReturnFromGraveyardTogether{Targets: effects.LegalTargetCardIDs(ctx), Tapped: true}.Apply(ctx)
})
