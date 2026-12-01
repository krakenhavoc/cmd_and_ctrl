package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// OldC003DestroyDamagedCreatureNoRegeneration is "destroy that creature. It can't be
// regenerated" for the creature a source dealt combat damage to (Phage the
// Untouchable): the object named on item.Params.Object, and only while it is still that
// object on the battlefield.
func OldC003DestroyDamagedCreatureNoRegeneration(g *game.Game, item *game.StackItem) error {
	ref := item.Params.Object
	c, ok := g.LookupCardForEffect(ref.ID)
	if !ok || c.ObjectEpoch != ref.Epoch {
		return nil
	}
	if z := g.FindCardZoneForEffect(ref.ID); z == nil || z.Kind != game.ZoneBattlefield {
		return nil
	}
	return DestroyTarget{Target: ref.ID, CantBeRegenerated: true}.Apply(NewContext(g, item))
}
