package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hand_anthem_internal_test.go is #8173 (bot111): an anthem or lord in
// hand is priced by what it would pump (Config.PriceHandAnthems).
//
// Each window is a logged main phase from bot111's audit, with the hand
// card's anthems as the view now stamps them (game.HandAnthems):
//   - 11100402 round 9, seat 0 (mono-white-weenie): Glorious Anthem at
//     +0.80 beside four creatures; Swiftfoot Boots was cast.
//   - 11100400 round 9, seat 0 (selesnya-tokens): Flowering of the White
//     Tree at +1.60 beside twenty creatures, sixteen of them tokens;
//     Finale of Devastation for X=12 was cast.
//   - 11100405 round 8, seat 2 (mardu-vampires): Legion Lieutenant at
//     +1.86 beside Edgar Markov and ten Vampire tokens; Nighthawk
//     Scavenger was cast and nine tokens attacked unpumped.
func TestHandAnthemsAreCastOverTheFlatPick(t *testing.T) {
	for _, tc := range []struct{ file, anthem, flat string }{
		{"testdata/bot111-glorious-anthem.json.gz", "Cast Glorious Anthem", "Cast Swiftfoot Boots"},
		{"testdata/bot111-flowering.json.gz", "Cast Flowering of the White Tree", "Cast Finale of Devastation for X=12"},
		{"testdata/bot111-legion-lieutenant.json.gz", "Cast Legion Lieutenant", "Cast Nighthawk Scavenger"},
	} {
		in := loadTestdataInput(t, tc.file)
		chose := func(set func(*Config)) string {
			cfg := DefaultConfig()
			set(&cfg)
			d, err := NewWithConfig(cfg).Decide(context.Background(), in)
			if err != nil {
				t.Fatal(err)
			}
			return in.Moves[d.Index].Label
		}
		// The logged pick is from before #8189, which turns the Glorious
		// Anthem window's Swiftfoot Boots into the first equip of the Sword
		// of Feast and Famine in play. So that switch is off too where the
		// log is reproduced. It decides only between the Boots and the
		// Sword: the other cases show that the anthem is not cast without
		// PriceHandAnthems, and is cast with it, whichever way #8189 is set.
		if got := chose(func(c *Config) { c.PriceHandAnthems, c.EquipBeforeEquipmentCast = false, false }); got != tc.flat {
			t.Errorf("%s, switch off: chose %q, want the logged %q, or the test shows nothing", tc.file, got, tc.flat)
		}
		if got := chose(func(c *Config) { c.PriceHandAnthems = false }); got == tc.anthem {
			t.Errorf("%s, switch off, the rest of the defaults on: chose %q, so the switch is not what casts it", tc.file, got)
		}
		if got := chose(func(*Config) {}); got != tc.anthem {
			t.Errorf("%s, default config: chose %q, want %q", tc.file, got, tc.anthem)
		}
		if got := chose(func(c *Config) { c.EquipBeforeEquipmentCast = false }); got != tc.anthem {
			t.Errorf("%s, #8189 off: chose %q, want %q", tc.file, got, tc.anthem)
		}
	}
}

// An anthem that would pump an opponent's creatures as well as the bot's
// counts theirs against the cast; one that reaches nothing adds nothing.
func TestHandAnthemValueCountsBothSides(t *testing.T) {
	in := loadTestdataInput(t, "testdata/bot111-glorious-anthem.json.gz")
	p := New()
	st := p.newState(in)
	var card, mine, theirs = -1, "", ""
	for i := range st.seat.Hand.Cards {
		if st.seat.Hand.Cards[i].Name == "Glorious Anthem" {
			card = i
		}
	}
	for id, c := range st.bf {
		if isCreature(c) && c.Controller == st.me && mine == "" {
			mine = id
		}
		if isCreature(c) && c.Controller != st.me && theirs == "" {
			theirs = id
		}
	}
	if card < 0 || mine == "" || theirs == "" {
		t.Fatal("the window has no Anthem, own creature or opposing creature")
	}
	c := st.seat.Hand.Cards[card]
	c.Anthems = c.Anthems[:0:0]
	if v := p.handAnthemValue(st, &c); v != 0 {
		t.Errorf("no anthem: %.2f, want 0", v)
	}
	c.Anthems = append(c.Anthems, protocol.AnthemView{Power: 1, Toughness: 1, Creatures: []string{mine}})
	own := p.handAnthemValue(st, &c)
	c.Anthems[0].Creatures = append(c.Anthems[0].Creatures, theirs)
	both := p.handAnthemValue(st, &c)
	if own <= 0 || both >= own {
		t.Errorf("own creature only: %.2f, with an opponent's too: %.2f; want positive, then less", own, both)
	}
}
