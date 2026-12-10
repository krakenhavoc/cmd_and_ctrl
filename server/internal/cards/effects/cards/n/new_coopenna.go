package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// New Coopenna — Kindred Plane — New Coopenna Pigeon (Unknown Event playtest,
// GAP7 seam S7-02; S82 GAP7 batch f196, #6479):
//
//	"When you planeswalk here and at the beginning of your upkeep, create three
//	 1/1 white Pigeon creature tokens with flying.
//	 Whenever chaos ensues, Pigeons you control gain annihilator 2 until end of
//	 turn. (Whenever a Pigeon you control attacks, defending player sacrifices two
//	 permanents of their choice.)"
//
// A plane (ADR 0216 slice 4); a Kindred plane is read as a plane
// (game.IsPlaneTypeLine, S7-02). "You" is the planar controller. The Pigeons that
// gain annihilator are the ones the controller controls as the chaos ability
// resolves (CR 611.2c): a Pigeon made later this turn does not get it, and one
// that is not a creature is not a Pigeon the rule reaches (it is read through the
// layered subtype).
//
// No simplification.
func init() {
	make3 := effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("New Coopenna — create three 1/1 white Pigeon creature tokens with flying",
		func(g *game.Game, item *game.StackItem) error {
			return effects.CreateToken{Template: effects.F196PigeonToken(), N: 3}.Apply(effects.NewContext(g, item))
		})
	chaos := effects.WheneverChaosEnsues("New Coopenna — Pigeons you control gain annihilator 2 until end of turn",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			pigeons := ctx.TextSubtypes("Pigeon")
			return effects.GrantKeywordUntilEOT{
				Match: effects.And(effects.Creature(), effects.YouControl(), func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
					for _, p := range pigeons {
						if c.HasSubtype(p) {
							return true
						}
					}
					return false
				}),
				Keywords: []string{"annihilator 2"},
				Label:    "New Coopenna — annihilator 2",
			}.Apply(ctx)
		})
	effects.Register(effects.Spec{
		OracleID:     "281b772d-f432-4040-85f2-374296732add",
		Name:         "New Coopenna",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{make3, chaos},
	})
}
