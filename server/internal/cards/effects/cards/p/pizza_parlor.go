package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pizza Parlor — Plane — New York (Unknown Event playtest, GAP7 seam S7-02,
// #6479):
//
//	"Whenever a nontoken creature you control enters, create a Food token.
//	 Whenever chaos ensues, you may sacrifice any number of artifacts.
//	 Creatures you control get +X/+X and gain haste until end of turn,
//	 where X is the number of artifacts sacrificed this way."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The
// sacrifice is Nyssa of Traken's "any number of artifacts" pick; the pump
// and haste follow it, X the number actually sacrificed (zero gives haste
// alone).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0313f39f-e6af-497a-8f7a-500cd43cbd4d",
		Name:         "Pizza Parlor",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				return ok && c.IsCreature() && !effects.IsToken(c)
			}, "Pizza Parlor — create a Food token", effects.Do(effects.CreateToken{Template: effects.FoodToken(), N: 1})),
			effects.WheneverChaosEnsues("Pizza Parlor — sacrifice any number of artifacts; creatures you control get +X/+X and gain haste",
				func(g *game.Game, item *game.StackItem) error {
					return effects.ChoosePermanents{
						Question: "Pizza Parlor — sacrifice any number of artifacts",
						Keyed:    pizzaParlorSacrificed,
						Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
							var out []uuid.UUID
							for _, c := range g.BattlefieldCardsForEffect() {
								if c.Controller == of && c.IsArtifact() {
									out = append(out, c.InstanceID)
								}
							}
							return out, 0, 0
						},
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

var pizzaParlorSacrificed = effects.RegisterPermanentsPick("prompt-run/pizza-parlor-sacrifice", effects.PermanentsDef{
	Sacrifice: true,
	Then: func(ctx *effects.Context, picked game.PromptedPicks) error {
		x := len(picked.Cards())
		yours := effects.And(effects.Creature(), effects.YouControl())
		if x > 0 {
			if err := (effects.BoostUntilEOT{Match: yours, Power: x, Toughness: x, Label: "Pizza Parlor — +X/+X"}).Apply(ctx); err != nil {
				return err
			}
		}
		return effects.GrantKeywordUntilEOT{Match: yours, Keywords: []string{"haste"}, Label: "Pizza Parlor — haste"}.Apply(ctx)
	},
})
