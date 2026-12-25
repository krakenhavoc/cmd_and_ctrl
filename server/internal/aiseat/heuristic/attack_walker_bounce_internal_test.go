package heuristic

import (
	"context"
	"testing"
)

// #7611, judged-41b97135-1738-s3: the vigilant 1/5 Ms. Bumbleflower
// bounces off both of the Garruk controller's untapped blockers, so the
// attack at Garruk, Cursed Huntsman on 2 loyalty is the one with nothing
// to lose, not the 1 at a player on 37.
func TestVigilantBounceOffGoesAtTheWalker(t *testing.T) {
	const garruk = "Attack Garruk, Cursed Huntsman with Ms. Bumbleflower"
	for _, on := range []bool{true, false} {
		in := loadStrengthPosition(t, "judged-41b97135-1738-s3")
		cfg := DefaultConfig()
		cfg.WalkerBounceOff = on
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		if d.Index < 0 || d.Index >= len(in.Moves) {
			t.Fatalf("on=%v: index %d", on, d.Index)
		}
		got := in.Moves[d.Index].Label
		if on && got != garruk {
			t.Fatalf("switch on: %q (%s), want %q", got, d.Reason, garruk)
		}
		if !on && got == garruk {
			t.Fatalf("switch off: %q, want today's attack at the player", got)
		}
	}
}

// Guard: without vigilance the attacker only costs a blocker, so the
// walker attack stays worth nothing and is not sent as a bounce-off.
func TestBounceOffAtTheWalkerNeedsVigilance(t *testing.T) {
	in := loadStrengthPosition(t, "judged-41b97135-1738-s3")
	found := false
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Name != "Ms. Bumbleflower" {
			continue
		}
		found = true
		var kept []string
		for _, a := range c.Abilities {
			if !keywordPrefix(a, "vigilance") {
				kept = append(kept, a)
			}
		}
		c.Abilities = kept
		if hasKeyword(c, "vigilance") {
			t.Fatal("vigilance still on the attacker")
		}
	}
	if !found {
		t.Fatal("no Ms. Bumbleflower")
	}
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	for i := range in.Moves {
		if in.Moves[i].Label != "Attack Garruk, Cursed Huntsman with Ms. Bumbleflower" {
			continue
		}
		ap := decode[attackParams](in.Moves[i].Params)
		if v, ok := p.walkerBounceOff(st, in.Moves[i], st.bf[ap.Attacker], st.bf[ap.Target]); ok {
			t.Fatalf("a bounce-off without vigilance priced %+.2f", v)
		}
		return
	}
	t.Fatal("no attack at Garruk on offer")
}
