package game

import (
	"math/rand/v2"
	"strings"
	"testing"
)

// composeAbilityKeyByHand is the composite ADR 0093 Decision 2 names,
// written out independently of the engine: the own key, then
// grantKeySeparator and the key of every grant that has one, in order.
func composeAbilityKeyByHand(own string, grants []GrantedAbility) string {
	var b strings.Builder
	b.WriteString(own)
	for _, g := range grants {
		if g.Key != "" {
			b.WriteString(grantKeySeparator)
			b.WriteString(g.Key)
		}
	}
	return b.String()
}

// TestComposeAbilityKeyAsBuilt pins composeAbilityKey's answer (#7231,
// perf7): every composite equals the one built by hand, on a first
// call, on a repeat, after the caller reuses its slice, and across the
// memo clearing itself at its bound.
func TestComposeAbilityKeyAsBuilt(t *testing.T) {
	for _, limit := range []int{composedAbilityKeyLimit, 7} {
		t.Run("", func(t *testing.T) {
			old := composedAbilityKeyLimit
			composedAbilityKeyLimit = limit
			t.Cleanup(func() { composedAbilityKeyLimit = old; resetComposedAbilityKeys() })
			resetComposedAbilityKeys()

			owns := []string{"", "oracle-a", "oracle-b", "oracle-a-r0", "token:soldier"}
			keys := []string{"", "grant:flying", "grant:lifelink", "grant:flying|grant:lifelink", "grant:trample", "grant:x"}
			rng := rand.New(rand.NewPCG(7226, 1))
			buf := make([]GrantedAbility, 0, 6)
			for i := 0; i < 20000; i++ {
				own := owns[rng.IntN(len(owns))]
				buf = buf[:0]
				for n := rng.IntN(6); n > 0; n-- {
					buf = append(buf, GrantedAbility{Key: keys[rng.IntN(len(keys))]})
				}
				want := composeAbilityKeyByHand(own, buf)
				if got := composeAbilityKey(own, buf); got != want {
					t.Fatalf("call %d: composeAbilityKey(%q, %v) = %q, want %q", i, own, buf, got, want)
				}
				// The caller's slice is reused for the next call; the
				// memo must not have kept it.
				if got := composeAbilityKey(own, buf); got != want {
					t.Fatalf("call %d repeat: got %q, want %q", i, got, want)
				}
			}
		})
	}
}

// TestComposeAbilityKeyRepeatAllocatesNothing: a permanent's composite
// asked again is not rebuilt (#7231). Before, every ask built a new
// string, which was 14% of all bytes allocated in the wide table's
// slowest game.
func TestComposeAbilityKeyRepeatAllocatesNothing(t *testing.T) {
	grants := []GrantedAbility{{Key: "grant:flying"}, {Key: "grant:lifelink"}, {Key: ""}, {Key: "grant:vigilance"}}
	want := composeAbilityKeyByHand("oracle-a", grants)
	if got := composeAbilityKey("oracle-a", grants); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if n := testing.AllocsPerRun(100, func() { _ = composeAbilityKey("oracle-a", grants) }); n != 0 {
		t.Fatalf("a repeat composite allocated %.1f times, want 0", n)
	}
}
