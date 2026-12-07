package cardsu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Unyaro — Plane — Zhalfir (March of the Machine Commander, S82 GAP8
// seam S8-07, #6479):
//
//	"At the beginning of your end step, if you planeswalked to Unyaro this
//	 turn, untap all creatures. They phase out until a player planeswalks.
//	 (Treat them and anything attached to them as though they didn't exist.)
//	 Whenever chaos ensues, create two 2/2 white and blue Knight creature
//	 tokens with vigilance."
//
// A plane (ADR 0216 §6). The end-step ability is an intervening if (CR
// 603.4) on a planeswalk to this plane object this turn by its planar
// controller (the starting plane was not planeswalked to, CR 901.5). It
// untaps every creature, whoever controls it, then phases those same
// creatures out with everything attached to them (CR 702.26g) off the untap
// step's clock: they phase in as the next player planeswalks (CR 901.11,
// game.PhaseOutUntilAPlayerPlaneswalksForEffect). The chaos ability makes
// the printed Knight token (Invasion of New Phyrexia's row).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "503fcc43-dafd-484b-a97f-bbd11eed66de",
		Name:         "Unyaro",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStepIfYouPlaneswalkedHereThisTurn(
				"Unyaro — untap all creatures; they phase out until a player planeswalks",
				func(g *game.Game, item *game.StackItem) error {
					var ids []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.IsCreature() {
							ids = append(ids, c.InstanceID)
						}
					}
					ctx := effects.NewContext(g, item)
					for _, id := range ids {
						if err := (effects.UntapTarget{Target: id}).Apply(ctx.AsGroupMember()); err != nil {
							return err
						}
					}
					g.PhaseOutUntilAPlayerPlaneswalksForEffect(item.SourceCardID, ids...)
					return nil
				}),
			effects.WheneverChaosEnsues("Unyaro — create two 2/2 white and blue Knight creature tokens with vigilance",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 white and blue Knight with vigilance"), N: 2})),
		},
	})
}
