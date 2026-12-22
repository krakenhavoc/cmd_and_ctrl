package testsr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// #7088: a spell that removes its target by returning it to its owner's
// hand declares RemovesByBounce, so the bot prices it at an
// indestructible permanent as removal. It does not declare
// RemovesByExile: that one tells the bot to sacrifice its own target in
// response, which against a bounce throws away a card it gets back.
func TestBounceSpellsDeclareRemovesByBounce(t *testing.T) {
	for _, c := range []struct{ id, name string }{
		{"c2898bbd-82a4-4d26-b6ee-169b0ebe71b4", "Into the Roil"},
		{"6f7ef1d1-c441-41ba-b7d6-6b7727ffcf04", "Repulse"},
	} {
		spec, ok := effects.Lookup(c.id)
		if !ok || spec.Name != c.name {
			t.Fatalf("%s is not registered under its oracle id", c.name)
		}
		if !spec.Purpose.RemovesByBounce {
			t.Errorf("%s does not declare RemovesByBounce", c.name)
		}
		if spec.Purpose.RemovesByExile {
			t.Errorf("%s declares RemovesByExile; a bounce does not lose the card", c.name)
		}
	}
}
