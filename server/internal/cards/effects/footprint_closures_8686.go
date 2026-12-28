package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// footprint_closures_8686.go — Nelly Borca, Impulsive Accuser's "suspect
// target creature. Then goad all suspected creatures" as a declared step
// (#8686), so her attack trigger no longer asks beside one it can't touch.

// SuspectTargetThenGoadSuspected is "suspect target creature. Then goad all
// suspected creatures" (CR 701.60a, CR 701.15a): each chosen target still
// legal as the item resolves is suspected (CR 608.2b; one that left, or is
// already suspected, is skipped), then the controller goads every suspected
// creature on the battlefield, theirs included. A single target that is gone
// by then counters the ability (CR 608.2b), so nothing is goaded; that is the
// resolution route's, not this step's.
//
// Its footprint is game.FootprintSuspectTargetsGoadSuspected, and the row
// needs a declared target clause to choose it from.
type SuspectTargetThenGoadSuspected struct{}

func (SuspectTargetThenGoadSuspected) Apply(ctx *Context) error {
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if err := (Suspect{Target: t.ID}).Apply(ctx); err != nil {
			return err
		}
	}
	return GoadAllMatching(ctx, func(_ *game.Game, c game.Card) bool { return c.Suspected })
}

func (SuspectTargetThenGoadSuspected) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintSuspectTargetsGoadSuspected}, true
}
