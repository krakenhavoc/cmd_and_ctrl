package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam6_h_there_helpers.go — shared bodies for There // They're //
// Their (S82 GAP6 group H, #5465), extracted from the cards that already
// printed them.

// TargetsCantBeBlockedThisTurn is "<up to N> target creatures can't be
// blocked this turn": each still-legal creature target (CR 608.2b) gets
// the restriction until end of turn. Ghostform's body, and They're's.
func TargetsCantBeBlockedThisTurn(label string) func(*game.StackItem, *Context) error {
	return func(_ *game.StackItem, ctx *Context) error {
		for _, t := range ctx.LegalTargets() {
			if t.Kind != game.TargetCard {
				continue
			}
			if err := (RestrictUntilEOT{Target: t.ID, Restrictions: game.CantBeBlocked, Label: label}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	}
}

// TargetOpponentGainsControlOfTargetCreature is "Target opponent gains
// control of target creature [you control]" with the opponent as the
// first clause and the creature as the second, for good (CR 611.2a: no
// duration is printed). Wrong Turn's body, and Their's.
func TargetOpponentGainsControlOfTargetCreature(label string) func(*game.StackItem, *Context) error {
	return func(_ *game.StackItem, ctx *Context) error {
		opp, ok := ctx.ClauseTarget(0)
		if !ok {
			return nil
		}
		creature, ok := ctx.ClauseTarget(1)
		if !ok || creature.Kind != game.TargetCard {
			return nil
		}
		return GainControl{
			Target:     creature.ID,
			Controller: opp.ID,
			Duration:   game.IndefiniteDuration(),
			Label:      label,
		}.Apply(ctx)
	}
}
