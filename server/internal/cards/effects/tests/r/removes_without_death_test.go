package testsr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// #6850: removal that takes a creature away without it dying declares
// RemovesByExile, as an exile does, so the bot sacrifices its creature
// in response for the death triggers the removal would lose: Chaos
// Warp's shuffle into a library, and Vraska, Betrayal's Sting's −2,
// which turns the creature into a Treasure (M3 30305, Sun Titan).
func TestRemovalWithoutDeathDeclaresItself(t *testing.T) {
	warp, ok := effects.Lookup("07a0cba9-8768-4fd9-a3d5-b0f83b4bf8e8")
	if !ok || warp.Name != "Chaos Warp" {
		t.Fatalf("Chaos Warp is not registered under its oracle id")
	}
	if !warp.Purpose.RemovesByExile {
		t.Errorf("Chaos Warp does not declare RemovesByExile")
	}
	vraska, ok := effects.Lookup("05d09c55-f551-4cb4-a8d2-4811dccc848d")
	if !ok || vraska.Name != "Vraska, Betrayal's Sting" || len(vraska.Activated) != 3 {
		t.Fatalf("Vraska, Betrayal's Sting is not registered with its three loyalty abilities")
	}
	if p := vraska.Activated[1].Purpose; !p.RemovesByExile {
		t.Errorf("Vraska's −2 declares %+v, want RemovesByExile", p)
	}
	if p := vraska.Activated[0].Purpose; p.RemovesByExile {
		t.Errorf("Vraska's 0 declares RemovesByExile")
	}
}

// #6850's steals: an Aura that takes control of what it enchants (Mind
// Control, Control Magic, Treachery) and Agent of Treachery's trigger
// take the creature without it dying, so they declare RemovesByExile.
// Act of Treason gives it back at end of turn and declares nothing.
func TestStealsDeclareRemovesByExile(t *testing.T) {
	for _, c := range []struct{ id, name string }{
		{"5912546a-acc2-448c-b042-64bdac5ec129", "Mind Control"},
		{"cd0d7141-46d2-4aa3-bc77-6b3b4513803e", "Control Magic"},
		{"8ed57194-7508-4aef-9373-64f7e80612d8", "Treachery"},
	} {
		spec, ok := effects.Lookup(c.id)
		if !ok || spec.Name != c.name {
			t.Fatalf("%s is not registered under its oracle id", c.name)
		}
		if !spec.Purpose.RemovesByExile || !effects.StealsEnchanted(spec) {
			t.Errorf("%s does not declare RemovesByExile", c.name)
		}
	}
	agent, ok := effects.Lookup("4cd82c7a-86df-4d29-b578-c009208c0d4b")
	if !ok || agent.Name != "Agent of Treachery" || len(agent.Triggered) == 0 {
		t.Fatalf("Agent of Treachery is not registered with its triggers")
	}
	if !agent.Triggered[0].Purpose.RemovesByExile {
		t.Errorf("Agent of Treachery's steal does not declare RemovesByExile")
	}
	if agent.Purpose.RemovesByExile {
		t.Errorf("Agent of Treachery's cast declares RemovesByExile; only its trigger steals")
	}
	treason, ok := effects.Lookup("9d08af23-9f4a-4097-9abc-3b17475ab744")
	if !ok || treason.Name != "Act of Treason" {
		t.Fatalf("Act of Treason is not registered under its oracle id")
	}
	if treason.Purpose.RemovesByExile {
		t.Errorf("Act of Treason declares RemovesByExile; its steal ends at end of turn")
	}
}

// #8046: Ashes to Ashes exiles both its targets, so it declares
// RemovesByExile and Selfless Spirit's indestructible is no answer to it.
func TestAshesToAshesDeclaresItsExile(t *testing.T) {
	spec, ok := effects.Lookup("944a52d9-bb14-43c5-8d05-2afaf023dc9f")
	if !ok || spec.Name != "Ashes to Ashes" {
		t.Fatalf("Ashes to Ashes is not registered under its oracle id")
	}
	if !spec.Purpose.RemovesByExile {
		t.Errorf("Ashes to Ashes does not declare RemovesByExile")
	}
}
