package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mv_animate_own_test.go is judged50's Config.ManaValueAnimateSparesOwn
// (#7583): Karn, the Great Creator's +1 at the bot's own artifact of mana
// value 0 kills it as a 0/0.

func noMVAnimateSparesOwn() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.ManaValueAnimateSparesOwn = false
	return heuristic.NewWithConfig(c)
}

func ownTreasure(id string) protocol.CardView {
	c := artifactCard(id, "Treasure", "")
	c.TypeLine, c.IsToken = "Token Artifact — Treasure", true
	return c
}

// judged-d21cdc1a-1190-s3: the +1 went at the bot's own Treasure, which
// died, over the +1 with no target.
func TestKarnPlusOneSparesTheBotsOwnTreasure(t *testing.T) {
	in := karnInput(t, ownTreasure(cardID(2)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Karn, the Great Creator: "+karnPlusOne {
		t.Errorf("the heuristic chose %q, want the +1 with no target", got)
	}
	if got := chose(t, in, decide(t, noMVAnimateSparesOwn(), in)); got != "Karn, the Great Creator: "+karnPlusOne+" targeting Treasure" {
		t.Errorf("with the switch off the heuristic chose %q, want the old pick, the Treasure", got)
	}
}

// The guard: an own artifact of mana value 1 or more becomes a creature
// the bot keeps, and an opponent's mana value 0 is still the kill.
func TestKarnPlusOneStillKillsAnOpponentsZeroBesideTheBotsTreasure(t *testing.T) {
	in := karnInput(t, ownTreasure(cardID(2)), opposingArtifact(cardID(3), "Everflowing Chalice", "{0}"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Karn, the Great Creator: "+karnPlusOne+" targeting Everflowing Chalice" {
		t.Errorf("the heuristic chose %q, want the +1 at the opponent's Everflowing Chalice", got)
	}
}
