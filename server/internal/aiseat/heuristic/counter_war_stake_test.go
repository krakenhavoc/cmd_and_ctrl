package heuristic

import (
	"context"
	"strings"
	"testing"
)

// TestCounterWarIsFoughtByStake pins #8483 on three recorded windows
// (seeds 1770000 turn 5, 1770002 turn 7 and 1771006 turn 6), each an
// opponent's counter at a spell of the bot's. Over a Wayfarer's Bauble the bot keeps its Counterspell; over its
// own Day of Judgment (a sweep it gains from) and its Dig Through Time
// (eight mana of cards) it still fights. Off, the Bauble war is fought too.
func TestCounterWarIsFoughtByStake(t *testing.T) {
	cases := []struct {
		file, fight string
		kept        bool
	}{
		{"testdata/bot177-bauble-war.json.gz", "Cast Counterspell targeting Fierce Guardianship", true},
		{"testdata/bot177-day-of-judgment-war.json.gz", "Cast Mana Drain targeting Swan Song", false},
		{"testdata/bot177-dig-through-time-war.json.gz", "Cast Negate targeting Mana Drain", false},
	}
	pick := func(cfg Config, file string) string {
		in := loadTestdataInput(t, file)
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	for _, c := range cases {
		got := pick(DefaultConfig(), c.file)
		if fought := strings.HasPrefix(got, c.fight); fought == c.kept {
			t.Errorf("%s: chose %q, want kept=%v", c.file, got, c.kept)
		}
	}
	off := DefaultConfig()
	off.CounterWarByStake = false
	if got := pick(off, cases[0].file); !strings.HasPrefix(got, cases[0].fight) {
		t.Errorf("switch off, Bauble war: chose %q, want %q as before", got, cases[0].fight)
	}
}

// TestCounterWarStakeOfTheBotsCommanderIsNeverKept: a counter at the bot's
// commander spell is fought for, whatever its board price.
func TestCounterWarStakeOfTheBotsCommanderIsNeverKept(t *testing.T) {
	in := loadTestdataInput(t, "testdata/bot177-bauble-war.json.gz")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	for id, c := range st.stack {
		if c.Controller != st.me {
			continue
		}
		if s, never := st.ownSpellStake(p.cfg, c, 3); never || s <= 0 {
			t.Fatalf("Bauble stake %.2f never=%v: want a plain positive stake", s, never)
		}
		c.IsCommander = true
		if _, never := st.ownSpellStake(p.cfg, st.stack[id], 3); !never {
			t.Errorf("a commander spell: want never kept")
		}
	}
}
