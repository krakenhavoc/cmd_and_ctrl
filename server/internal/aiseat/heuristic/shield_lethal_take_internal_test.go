package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shield_lethal_take_internal_test.go pins #10383 on look49's window:
// seed 474701206 (curated table 2, mono-green-stompy, mono-white-weenie,
// boros-voltron, wubrg-dragons, game 7), round 9, declare attackers, seq
// 1409. wubrg-dragons is on 3 life with Teferi's Protection, Utter End and
// Infernal Grasp in hand, and The Ur-Dragon and Jegantha untapped; seven
// creatures attack it for 10. Develop cast Utter End at the attacking
// Mikaeus, the Lunarch, which left Teferi's Protection uncastable.

const utterAtMikaeus = "Cast Utter End targeting Mikaeus, the Lunarch"

func shieldKeepOff() Config {
	c := DefaultConfig()
	c.AttackTakeKeepsShield = false
	return c
}

// TestUtterEndWaitsForTeferisProtection: Mikaeus's removal leaves 5
// coming at 3 after the best blocks, so the cast waits for the fog.
func TestUtterEndWaitsForTeferisProtection(t *testing.T) {
	in := loadWindow(t, "look49-utter-end-strands-tp")
	if got := decideLabel(t, shieldKeepOff(), in); got != utterAtMikaeus {
		t.Fatalf("AttackTakeKeepsShield off: chose %q, want %q as develop did; the test no longer shows the difference", got, utterAtMikaeus)
	}
	got := decideLabel(t, DefaultConfig(), in)
	t.Logf("chose %q", got)
	if strings.HasPrefix(got, "Cast Utter End") {
		t.Errorf("chose %q: Utter End's mana is Teferi's Protection's", got)
	}
}

// TestTakeLeavesLethalOnTheWindow: every single attacker's removal
// leaves the attack lethal (6 after the best blocks). On 5, Mikaeus's
// leaves 5 and a 2/2 Human's 4; on 7 the attack isn't lethal.
func TestTakeLeavesLethalOnTheWindow(t *testing.T) {
	in := loadWindow(t, "look49-utter-end-strands-tp")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	mikaeus, human := -1, -1
	for i, m := range in.Moves {
		switch m.Label {
		case utterAtMikaeus:
			mikaeus = i
		case "Cast Utter End targeting Human":
			if human < 0 {
				human = i
			}
		}
	}
	if mikaeus < 0 || human < 0 {
		t.Fatal("the window's Utter End moves are missing")
	}
	if got := st.bestBlockedDamage(nil); got != 6 {
		t.Fatalf("damage after the best blocks: %d, want 6", got)
	}
	for _, c := range []struct {
		life       int
		move       int
		name       string
		wantLethal bool
	}{
		{3, mikaeus, "Mikaeus on 3", true},
		{3, human, "a Human on 3", true},
		{5, mikaeus, "Mikaeus on 5", true},
		{5, human, "a Human on 5", false},
		{7, mikaeus, "Mikaeus on 7 (not lethal)", false},
	} {
		st.myEval.Life = c.life
		if got := p.takeLeavesLethal(st, in.Moves[c.move]); got != c.wantLethal {
			t.Errorf("%s: takeLeavesLethal %v, want %v", c.name, got, c.wantLethal)
		}
	}
}

// TestTeferisProtectionAfterBlocks: the same game on the branch, seq
// 1421. Utter End waited, the bot blocked Mikaeus and the Spirit, and 9
// comes at 3 life. Teferi's Protection (+18.64) was waited for the held
// Utter End at Adeline (+19.62, a commander whose next hit kills the
// bot), and the bot died.
func TestTeferisProtectionAfterBlocks(t *testing.T) {
	in := loadWindow(t, "look49-tp-after-blocks")
	if got := decideLabel(t, shieldKeepOff(), in); got != "Pass priority" {
		t.Fatalf("AttackTakeKeepsShield off: chose %q, want the pass the log has; the test no longer shows the difference", got)
	}
	if got := decideLabel(t, DefaultConfig(), in); got != "Cast Teferi's Protection" {
		t.Errorf("chose %q, want Teferi's Protection", got)
	}
}

// TestLabyrinthWaitsForTakeTheBait: #9574's seed 9510070 window. On 10
// life, 24 comes after the best blocks; without the Patron of the Vein
// (Soul Snare is exiling it) and the 5/5 Vampire, 11 still does. Take the
// Bait in hand prevents it, so Labyrinth of Skophos's {4} waits.
func TestLabyrinthWaitsForTakeTheBait(t *testing.T) {
	in, _ := activatedRemovalWindow(t, afterSnare, remove(protocol.PurposeView{RemovesByExile: true}))
	if got := windowPick(t, in, func(c *Config) { c.AttackTakeKeepsShield = false }); !strings.HasSuffix(got, "targeting Vampire") {
		t.Fatalf("AttackTakeKeepsShield off: chose %q, want the Labyrinth at the Vampire; the test no longer shows the difference", got)
	}
	if got := windowPick(t, in, nil); strings.HasPrefix(got, "Labyrinth of Skophos") {
		t.Errorf("chose %q: the Labyrinth's mana is Take the Bait's", got)
	}
}

// dropFromHand takes the named card out of the bot's hand in the window.
func dropFromHand(t *testing.T, in *aiseat.Input, name string) {
	t.Helper()
	for i := range in.View.Seats {
		s := &in.View.Seats[i]
		for j, c := range s.Hand.Cards {
			if c.Name == name {
				s.Hand.Cards = append(s.Hand.Cards[:j], s.Hand.Cards[j+1:]...)
				s.Hand.Count--
				return
			}
		}
	}
	t.Fatalf("no %s in hand", name)
}
