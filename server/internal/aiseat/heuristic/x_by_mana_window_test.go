package heuristic

import "testing"

// Seed 9420030: on turn 9 explore reveals Walking Ballista; on turn 5 The
// Eldest Reborn takes a card from a hand of six with Genesis Hydra in it.
// On four mana the Hydra now sits between Ranging Raptors and Whiptongue
// Hydra, and the least of the hand is an Island.
func TestXCardPromptWindows(t *testing.T) {
	off := func(c *Config) { c.XCardsByMana = false }
	recordedPrompt(t, "9420-explore-ballista", off, "Put it into your graveyard", "Leave it on top")
	recordedPrompt(t, "9420-discard-hydra", off, "choose Genesis Hydra", "choose Island")
}
