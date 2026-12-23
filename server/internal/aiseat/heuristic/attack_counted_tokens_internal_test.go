package heuristic

import (
	"strings"
	"testing"
)

// attack_counted_tokens_internal_test.go is #7381 (judged36's
// judged-0dae6b33-650-s0, recaptured from seed 951706 as
// judged-20d9b08a-650-s0): blc-peace-offering's round 4, Jacked Rabbit
// 2/3 untapped, its attack trigger two 1/1 Rabbits. heuristic1's Cats
// and Voice of Victory and heuristic3's Mirko can't kill it;
// heuristic2's Lamentation can. The frozen view carries the attack row
// #7381 declares.
func TestJackedRabbitAttacksForItsRabbits(t *testing.T) {
	in := loadStrengthPosition(t, "judged-20d9b08a-650-s0")
	got := decidedLabel(t, DefaultConfig(), in)
	if got != "Attack heuristic1 with Jacked Rabbit" && got != "Attack heuristic3 with Jacked Rabbit" {
		t.Errorf("on: chose %q, want the Rabbit at a seat that can't kill it", got)
	}
	off := DefaultConfig()
	off.AttackCountedTokens = false
	if got := decidedLabel(t, off, in); !strings.HasPrefix(got, "Pass") {
		t.Errorf("off: chose %q, want the old pass; the test no longer shows the switch", got)
	}
}
