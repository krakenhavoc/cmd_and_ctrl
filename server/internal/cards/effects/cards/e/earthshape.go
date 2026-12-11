package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Earthshape — Instant {2}{W}:
//
//	"Earthbend 3. Then each creature you control with power less than
//	 or equal to that land's power gains hexproof and indestructible
//	 until end of turn. You gain hexproof until end of turn."
//
// The #1282 proof card for earthbend. ADR 0081 deferred it because it
// "reads the animated land's power afterwards", and afterwards is the
// whole problem: the counters are the one part of earthbend that can
// PAUSE (a CR 616 ordering prompt between two counter replacements —
// a Doubling Season beside a Hardened Scales), and read on the next
// line "that land's power" is the 0/0 body with no counters on it. The
// sweep is `Earthbend.Then`, which rides the counter placement's
// continuation and runs when the counters are really there.
//
// "That land's power" is read ONCE, when the sentence runs, and the
// affected set is fixed then too (CR 611.2c): a creature that grows
// past the land later in the turn keeps its hexproof. The land itself
// is a creature you control with power equal to its own, so it is
// shielded as well — which is the printed result, not an accident.
//
// "You gain hexproof" is GainPlayerKeyword, the player-level grant
// Dawn's Truce uses, for the printed duration.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "300f17a2-1594-40cb-9187-952898a83622",
		Name:         "Earthshape",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerProtect | game.AnswerSurvive | game.AnswerAnimate},
		Targets:      effects.EarthbendTargets(),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			land := effects.FirstLegalBattlefieldTarget(ctx)
			if land == uuid.Nil {
				return nil
			}
			then := ctx.ItemTail(earthshapeShieldTail)
			then.Carry = []uuid.UUID{land}
			return effects.Earthbend{Target: land, N: 3, Then: then}.Apply(ctx)
		},
	})
}

// earthshapeShieldTail is "Then each creature you control with power less
// than or equal to that land's power gains hexproof…" once the counters have
// landed; Carry is the land. An on-disk key: never renamed, never reused.
var earthshapeShieldTail = effects.CardTail("earthshape/shield", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	return earthshapeShield(ctx, o.Tail.Carry[0])
})

// earthshapeShield is everything after "Then".
func earthshapeShield(ctx *effects.Context, land uuid.UUID) error {
	g := ctx.Game
	// The counters just landed; CurrentPower adds them on top of the
	// layered 0/0, and the recompute makes the layered half current.
	g.RecomputeLayersIfStaleLocked()
	if c, ok := g.LookupCardForEffect(land); ok && effects.OnBattlefield(g, land) {
		limit := c.CurrentPower()
		if err := (effects.GrantKeywordUntilEOT{
			Match: effects.And(effects.Creature(), effects.YouControl(), func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
				return c.CurrentPower() <= limit
			}),
			Keywords: []string{"hexproof", "indestructible"},
			Label:    "Earthshape — hexproof and indestructible",
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return effects.GainPlayerKeyword{
		Player:   ctx.Controller(),
		Keyword:  effects.KeywordHexproof,
		Label:    "Earthshape — you gain hexproof",
		Duration: effects.DurationUntilEndOfTurn(ctx),
	}.Apply(ctx)
}
