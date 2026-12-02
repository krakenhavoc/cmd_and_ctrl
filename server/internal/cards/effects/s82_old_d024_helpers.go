package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_d024_helpers.go — Odyssey, gap batch d024 (#5613).

// DestroyFirstLegalTargetNoRegen is "Destroy target <creature>. It can't be
// regenerated": the first target still legal as the ability resolves is destroyed
// ignoring regeneration shields (CR 701.19c); a target gone in response is skipped
// (CR 608.2b). Phyrexian Bloodstock and Zombie Assassin share it.
func DestroyFirstLegalTargetNoRegen(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return DestroyTarget{Target: id, CantBeRegenerated: true}.Apply(ctx)
}
