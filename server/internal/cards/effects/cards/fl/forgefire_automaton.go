package cardsfl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Forgefire Automaton — Artifact Creature — Construct {7}, 8/5 (Alchemy: The
// Brothers' War, S82 GAP7 f118, #6479):
//
//	"Prototype {2}{B} — 3/2
//	 At the beginning of your upkeep, return target creature card with power
//	 less than this creature's power from your graveyard to the battlefield.
//	 Its base power perpetually becomes equal to this creature's power."
//
// Prototype is the engine's (CR 718), so the power read is the prototyped
// 3 or the full 8. The target's power is compared with this creature's power
// as the trigger is put on the stack; the base power the returned card is
// given is this creature's power as it resolves, from last-known information
// when the Automaton has left (CR 608.2h). The change is the card's own
// (S7-04), a layer 7b base-power setting that later pumps still add to.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f580bb85-819e-4aef-8e0a-75ad0a88e0a4",
		Name:         "Forgefire Automaton",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WithTargetsFrom(
				effects.AtYourUpkeep("Forgefire Automaton — return target creature card with power less than this creature's power from your graveyard to the battlefield; its base power perpetually becomes equal to this creature's power",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						t, ok := effects.FirstLegalTarget(ctx)
						if !ok || t.Kind != game.TargetCard {
							return nil
						}
						power := effects.PowerNowOrLastKnown(g, item.SourceCardID)
						if err := (effects.ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneBattlefield}).Apply(ctx); err != nil {
							return err
						}
						return effects.PerpetuallyModifyCard(ctx, t.ID, game.SetBasePowerMod(power))
					}),
				func(_ game.TriggerContext, source *game.Card, _ *game.Game) *game.TargetSpec {
					power := source.CurrentPower()
					return &game.TargetSpec{
						Mode: "card_in_graveyard", Label: "target creature card with power less than this creature's power in your graveyard",
						Zones: []game.ZoneKind{game.ZoneGraveyard},
						CardOK: func(g *game.Game, caster uuid.UUID, c game.Card, _ game.ZoneKind) bool {
							return c.IsCreature() && c.Owner == caster && g.PowerAnywhereForEffect(c) < power
						},
						Min: 1, Max: 1,
					}
				}),
		},
	})
}
