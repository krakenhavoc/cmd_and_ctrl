package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Riptide Island — Plane — Dominaria (March of the Machine Commander, S82
// gap7 f003, #6479):
//
//	"When you planeswalk to Riptide Island and at the beginning of your
//	 upkeep, create two 1/1 colorless Sliver creature tokens.
//	 Whenever chaos ensues, Slivers you control gain haste and get +X/+X
//	 until end of turn, where X is the number of Slivers you control."
//
// A plane (ADR 0216 §6), "you" being the planar controller (CR 901.6). The
// first is ONE ability with two trigger conditions (Antarctic Research
// Base's shape). The chaos ability (CR 311.7) counts the Slivers the
// planar controller controls as it resolves and locks in the affected set
// then (CR 611.2c): a Sliver that enters later this turn gets nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "91fe554b-13db-451d-ab25-717ab2b70649",
		Name:         "Riptide Island",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Riptide Island — create two 1/1 colorless Sliver creature tokens",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 colorless Sliver"), N: 2})),
			effects.WheneverChaosEnsues("Riptide Island — Slivers you control gain haste and get +X/+X until end of turn (X = Slivers you control)",
				riptideIslandChaos),
		},
	})
}

// riptideIslandChaos is the chaos ability: X is read once, then the
// Slivers the planar controller controls get +X/+X and gain haste.
func riptideIslandChaos(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	slivers := effects.And(effects.Subtype("Sliver"), effects.YouControl())
	x := len(effects.MatchingBattlefield(ctx, slivers))
	if x == 0 {
		return nil
	}
	if err := (effects.BoostUntilEOT{Match: slivers, Power: x, Toughness: x, Label: "Riptide Island — +X/+X"}).Apply(ctx); err != nil {
		return err
	}
	return effects.GrantKeywordUntilEOT{Match: slivers, Keywords: []string{"haste"}, Label: "Riptide Island — haste"}.Apply(ctx)
}
