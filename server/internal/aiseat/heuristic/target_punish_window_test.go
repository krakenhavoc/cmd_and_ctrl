package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// target_punish_window_test.go is judged111's windows for #9045 and #9047,
// as recorded, with what the catalog now declares of Giggling Skitterspike
// and Chalice of the Void added to their rows.

func windowPick(t *testing.T, in aiseat.Input, off func(*Config)) string {
	t.Helper()
	cfg := DefaultConfig()
	if off != nil {
		off(&cfg)
	}
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if d.Index < 0 {
		return "<decline>"
	}
	t.Logf("%s: %s", in.Moves[d.Index].Label, d.Reason)
	return in.Moves[d.Index].Label
}

// Seed 11110303, round 10: at 8 life a Cryptic Command aimed at a 6/6
// Skitterspike costs 6 of it.
func TestCrypticCommandSparesTheSkitterspike(t *testing.T) {
	in := loadTestdataInput(t, "testdata/judged111-cryptic-skitterspike.json.gz")
	free := func(c *Config) { c.PriceTargetPunishers = false }
	const spike = "targeting Giggling Skitterspike"
	if got := windowPick(t, in, free); !strings.HasSuffix(got, spike) {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
	if got := windowPick(t, in, nil); strings.HasSuffix(got, spike) {
		t.Errorf("chose %q; its trigger takes 6 of the bot's 8 life", got)
	}
}

// Seed 11110201, round 12: Wayfarer's Bauble into the bot's own Chalice of
// the Void on one counter.
func TestNoBaubleIntoItsOwnChalice(t *testing.T) {
	in := loadTestdataInput(t, "testdata/judged111-bauble-into-chalice.json.gz")
	free := func(c *Config) { c.ReadsManaValueCounters = false }
	const bauble = "Cast Wayfarer's Bauble"
	if got := windowPick(t, in, free); got != bauble {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
	if got := windowPick(t, in, nil); got == bauble || got == "Pass priority" {
		t.Errorf("chose %q; the Chalice counters the Bauble, and other casts are left", got)
	}
}

// Seed 11110201, round 11: Chalice for X=1. The bot held no card of mana
// value 1 (it drew the Bauble a turn later), so the cast stands; with a
// Bauble in hand it does not.
func TestChaliceXCountsItsOwnHand(t *testing.T) {
	const chalice = "Cast Chalice of the Void for X=1"
	in := loadTestdataInput(t, "testdata/judged111-chalice-x1.json.gz")
	if got := windowPick(t, in, nil); got != chalice {
		t.Errorf("chose %q; nothing in hand is countered", got)
	}
	later := loadTestdataInput(t, "testdata/judged111-bauble-into-chalice.json.gz")
	for i := range in.View.Seats {
		for _, c := range later.View.Seats[i].Hand.Cards {
			if c.Name == "Wayfarer's Bauble" {
				in.View.Seats[i].Hand.Cards = append(in.View.Seats[i].Hand.Cards, c)
			}
		}
	}
	if got := windowPick(t, in, nil); got == chalice {
		t.Errorf("chose %q with a Bauble in hand", got)
	}
	if got := windowPick(t, in, func(c *Config) { c.ReadsManaValueCounters = false }); got != chalice {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
}
