package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Esper — Plane — Alara (March of the Machine Commander, S82 gap7 f001,
// #6479):
//
//	"Artifact spells cost {1} less to cast.
//	 Whenever chaos ensues, creatures you control that are white, blue,
//	 and/or black become artifacts in addition to their other types until
//	 end of turn. Then each artifact creature you control gains vigilance,
//	 menace, and lifelink until end of turn."
//
// A plane (ADR 0216 §6). The cost reduction is every player's artifact
// spells (CR 601.2f), read from the command zone while the plane is face up
// (CR 901.7, the planar cost-modifier walk); it reduces only generic mana.
// The chaos ability (CR 311.7) fixes its first set as it resolves (CR
// 611.2c): each white, blue and/or black creature the planar controller
// controls gains the artifact type in layer 4 until end of turn. Then the
// second set is read with that change in place, so an artifact creature of
// any colour, and each creature that just became one, gains the three
// keywords in layer 6 until end of turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4eebfaf3-18da-4661-b6a5-d874585e170a",
		Name:         "Esper",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Artifact spells cost {1} less to cast.", effects.ArtifactSpell()),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Esper — your white, blue and black creatures become artifacts; then each artifact creature you control gains vigilance, menace and lifelink until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					esperish := effects.Or(effects.OfColor("W"), effects.OfColor("U"), effects.OfColor("B"))
					for _, c := range effects.MatchingBattlefield(ctx, effects.And(effects.Creature(), effects.YouControl(), esperish)) {
						if err := (effects.ScopedEffectFor{
							Target:   c.InstanceID,
							Mods:     []game.Mod{game.AddTypesMod("Artifact")},
							Duration: effects.DurationUntilEndOfTurn(ctx),
							Label:    "Esper — an artifact in addition to its other types until end of turn",
						}).Apply(ctx.AsGroupMember()); err != nil {
							return err
						}
					}
					return effects.GrantKeywordUntilEOT{
						Match:    effects.And(effects.Artifact(), effects.Creature(), effects.YouControl()),
						Keywords: []string{"vigilance", "menace", "lifelink"},
						Label:    "Esper — vigilance, menace and lifelink until end of turn",
					}.Apply(ctx)
				}),
		},
	})
}
