package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_d089_helpers.go — S82 gap batch d089 (Future Sight, #5594).

// DestroyEnchantedPermanent is "destroy enchanted <permanent>" as an Aura's
// ability resolves (Pooling Venom, Yoke of the Damned): the permanent the Aura
// is attached to now, which may take the Aura with it. An Aura that is no
// longer attached destroys nothing.
func DestroyEnchantedPermanent(g *game.Game, item *game.StackItem) error {
	host := AttachedHostFor(g, item.SourceCardID)
	if host == nil {
		return nil
	}
	return DestroyTarget{Target: host.InstanceID}.Apply(NewContext(g, item))
}
