package testsr

import (
	"strings"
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
		// Bounce spells with their own resolution (#7088's second list).
		{"0ab090db-f8fc-42ff-95db-e9370796db97", "Perilous Voyage"},
		{"14d5ed90-0aa7-48f0-9017-83912b9e89d1", "Geistwave"},
		{"18d16129-da25-4120-a343-64ce962abba2", "Unexplained Disappearance"},
		{"1c2829b7-f73f-4023-95f3-9cd40b4125d7", "Voyage's End"},
		{"1e0bb57a-f5c7-45e9-b5b9-5bb3ec930108", "Ephara's Dispersal"},
		{"4ad34f85-a185-458a-a7a1-eb60f7efce5b", "Brackish Blunder"},
		{"624bdbfb-b611-43b6-a3c5-cc8b11dbfaae", "Consign to Dream"},
		{"64883ef2-c536-42e2-b52f-cfd1984fcdfd", "Fading Hope"},
		{"7f527852-bf7d-43a3-be0b-784c73ed88aa", "Whirlpool Whelm"},
		{"863bb8d8-4571-4775-87e3-d6f3ec88c835", "Consuming Vortex"},
		{"8b1fc306-0d8f-4edb-b197-2e99f10c599e", "Boing!"},
		{"8cb36a67-9206-4665-a03f-64f52ba559c4", "Into the Flood Maw"},
		{"8ef3dd68-f6a1-43b9-8837-40b326019b1b", "Call to Heel"},
		{"98014ad2-7a2b-45f5-808c-edd4d0b2c597", "Lost in the Mist"},
		{"a1408bae-ed5f-4837-a1a7-438dc30a2786", "Vapor Snag"},
		{"a6e12be3-4166-4bd7-8254-e28b7c8588c7", "Expel from Orazca"},
		{"ac914d98-221e-426c-8a50-342896b15f9e", "Snap"},
		{"ccfb612a-762d-41a7-bc3d-268c6abf8e85", "Arrester's Admonition"},
		{"cfee4ba9-3cf2-4e8b-a4a7-21974828cd54", "Select for Inspection"},
		{"e88de17c-086d-4e2a-b5b2-2f9f57ca7c0f", "Snapback"},
		{"fbc7350c-d392-44bf-92f7-8dd4743a73b4", "Serum Snare"},
		{"fe4bbe82-1d6b-4f3d-8cc0-f6df22d9e9fb", "Failed Fording"},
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

// #7088's mode half: a modal spell's "Return target … to its owner's
// hand." bullet declares RemovesByBounce on the mode, so the bot prices
// that mode's pick of an indestructible permanent as removal. Its other
// bullets declare none: Crosis's Charm's destroy still fails against
// indestructible.
func TestBounceModesDeclareRemovesByBounce(t *testing.T) {
	for _, c := range []struct{ id, name string }{
		{"0e71fc56-0332-4e5e-8658-9257cc0d8a1d", "Steel Sabotage"},
		{"387ae7be-1cb5-4ae8-bb63-edf4941945a9", "Grixis Charm"},
		{"56148ae7-a9df-4771-8d53-d9ffb815c884", "Sublime Epiphany"},
		{"67af9477-82b2-459e-8c09-b9a93a1d1c94", "Fantastic Elasticity"},
		{"7052fbd6-94df-41a9-a382-641701086804", "Silumgar's Command"},
		{"93ee2ea1-4f9b-47dd-b7d4-b0ed5a26d719", "Applied Biomancy"},
		{"9c0f7cdc-9095-40ae-bf83-75a5ffda72b9", "Quandrix Command"},
		{"a3e51a35-09df-4189-b131-08a21e6a557d", "Cryptic Command"},
		{"a84f0b11-5c59-4bab-81ef-a84470fb2ade", "Very Cryptic Command"},
		{"b5c8e24a-f4d7-42dc-8117-905ad0bad888", "Atlantis Attacks"},
		{"b8d66cd6-15db-41ff-bae3-60f1aad3ea23", "Seedling Charm"},
		{"cd11c27b-9368-4622-bc5a-2e0b993cc42b", "Mystic Confluence"},
		{"e59d70a2-40ac-45b0-995d-65b9caa290c8", "Crosis's Charm"},
	} {
		spec, ok := effects.Lookup(c.id)
		if !ok || !strings.HasPrefix(spec.Name, c.name) {
			t.Fatalf("%s is not registered under its oracle id", c.name)
		}
		if spec.Modes == nil {
			t.Fatalf("%s has no modes", c.name)
		}
		bounces := 0
		for _, o := range spec.Modes.Options {
			isBounce := strings.HasPrefix(o.Label, "Return") && strings.Contains(o.Label, "hand")
			switch {
			case isBounce && o.Purpose.RemovesByBounce:
				bounces++
			case !isBounce && o.Purpose.RemovesByBounce:
				t.Errorf("%s: %q declares RemovesByBounce and is not a bounce", c.name, o.Label)
			}
			if o.Purpose.RemovesByExile {
				t.Errorf("%s: %q declares RemovesByExile; a bounce does not lose the card", c.name, o.Label)
			}
		}
		if bounces != 1 {
			t.Errorf("%s: %d bounce modes declare RemovesByBounce, want 1", c.name, bounces)
		}
	}
}
