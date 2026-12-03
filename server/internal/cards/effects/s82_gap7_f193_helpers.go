package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// SagaGainsItself is a Saga chapter "This Saga gains "<ability>."" (Jace's
// Saga, after Urza's Saga): the Saga gives itself the registered bundle
// `key` for the rest of the game (no stated duration, CR 611.2a), pinned to
// this object, so it ends when the Saga leaves the battlefield and a Saga
// that comes back is a new object without it (CR 400.7). The grant is a
// ScopedEffect record, data.
func SagaGainsItself(key, label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if SourceIsNewObject(g, item) {
			return nil
		}
		saga := item.SourceCardID
		return GrantAbilitiesFor{
			Target:   saga,
			Keys:     []string{key},
			Duration: g.PinnedTo(game.IndefiniteDuration(), saga),
			Label:    label,
		}.Apply(NewContext(g, item))
	}
}
