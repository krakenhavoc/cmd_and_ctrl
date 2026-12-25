package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mount Keralia — Plane — Regatha (Planechase Anthology, S82 gap8 g053, S8-32):
//
//	"At the beginning of your end step, put a pressure counter on Mount
//	 Keralia.
//	 When you planeswalk away from Mount Keralia, it deals damage equal to
//	 the number of pressure counters on it to each creature and each
//	 planeswalker.
//	 Whenever chaos ensues, prevent all damage that planes named Mount
//	 Keralia would deal this game to permanents you control."
//
// A plane (ADR 0216 §6). The counters are Aplan Mortarium's, on the
// face-up card. Planeswalked away from, the plane is a new object (CR
// 901.7a), so the departure ability reads the counters it had as it left
// (CR 603.10a, the trigger's snapshot) and the damage's source is the
// plane as it last existed. The chaos ability (CR 311.7) makes a CR
// 615.1a shield for the rest of the game, controlled by the planar
// controller: any source that is a plane named Mount Keralia (this card
// or a later one, CR 201.2), to any permanent that player controls as the
// damage would be dealt.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e0dc9986-1099-4189-bfff-8f41bab9019d",
		Name:         "Mount Keralia",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Mount Keralia — put a pressure counter on Mount Keralia",
				func(g *game.Game, item *game.StackItem) error {
					g.PutCountersOnFaceUpPlanarCardForEffect(item.SourceCardID, mountKeraliaPressure, 1)
					return nil
				}),
			effects.TriggerWithSweep(effects.WhenYouPlaneswalkAwayFromThis("Mount Keralia — it deals damage equal to the number of pressure counters on it to each creature and each planeswalker",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					obj := ctx.Trigger().Object
					if obj == nil || obj.Counters[mountKeraliaPressure] <= 0 {
						return nil
					}
					var ids []uuid.UUID
					for _, c := range g.Battlefield.Cards {
						if c.IsCreature() || c.IsPlaneswalker() {
							ids = append(ids, c.InstanceID)
						}
					}
					return effects.DealDamageToEachThen(ctx, ids, obj.Counters[mountKeraliaPressure], effects.RecipientThen{})
				}), game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, AmountCounted: game.SweepCountCountersOnSource}),
			effects.WheneverChaosEnsues("Mount Keralia — prevent all damage that planes named Mount Keralia would deal this game to permanents you control",
				func(g *game.Game, item *game.StackItem) error {
					g.PreventDamageFromSourceThisTurnForEffect(game.DamageShield{
						EffectSource: item.SourceCardID,
						Controller:   item.Controller,
						Queries:      []game.PermanentQuery{{Types: []string{"Plane"}, Names: []string{"Mount Keralia"}}},
						Recipients:   game.DamageRecipientFilter{Permanents: true, Controller: game.RecipientControllerYou},
						Duration:     game.IndefiniteDuration(),
						Label:        "Mount Keralia — prevent all damage planes named Mount Keralia would deal this game to permanents you control",
					})
					return nil
				}),
		},
	})
}

// mountKeraliaPressure is the counter kind on the plane.
const mountKeraliaPressure = "pressure"
