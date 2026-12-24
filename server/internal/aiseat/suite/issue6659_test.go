package suite

import (
	"context"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestCommanderBeforeWhatItMakesBetterPositions pins #6659's last judged
// windows (heuristic/plan_discount.go): Goreclaw, Terror of Qal Sisma
// before the creatures its discount pays for (Config.PlanCastDiscounts),
// and Tatyova, Benthic Druid before the land and Wurmcoil Engine
// (Config.PlanLandfallTwoTurns). The two Goreclaw views carry the
// cast_discount a live view sends, added to the frozen ones.
func TestCommanderBeforeWhatItMakesBetterPositions(t *testing.T) {
	off := map[string]func(*heuristic.Config){
		"judged-84c081bf-405-s1": func(c *heuristic.Config) { c.PlanCastDiscounts = false },
		"judged-7797184a-450-s0": func(c *heuristic.Config) { c.PlanCastDiscounts = false },
		"judged-29aa56f7-757-s1": func(c *heuristic.Config) { c.PlanLandfallTwoTurns = false },
	}
	seen := 0
	for _, p := range loadStrength(t) {
		turnOff := off[p.ID]
		if turnOff == nil {
			continue
		}
		seen++
		run := func(cfg heuristic.Config) Result {
			return Run(context.Background(), []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
		}
		if r := run(heuristic.DefaultConfig()); r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", p.ID, r.Label, r.Reason)
		}
		cfg := heuristic.DefaultConfig()
		turnOff(&cfg)
		if r := run(cfg); r.Outcome == OutcomeAgree {
			t.Errorf("%s: with the switch off it still agrees; the switch is not what fixes it", p.ID)
		}
	}
	if seen != len(off) {
		t.Errorf("found %d of #6659's %d positions in %s", seen, len(off), strengthDir)
	}
}

// TestTatyovaBeforeWurmcoilWithTheSearchStamped is the same Tatyova window
// with what a live view sends now: Frantic Search declares the three lands
// it untaps (#6767), which the frozen view predates. The bot opens with the
// Search, whose lands come back, so the move is not the judged one. What
// PlanLandfallTwoTurns decides is the cast after it: Tatyova, still ahead
// of the turn's land, where the bot went on to Wurmcoil Engine before.
func TestTatyovaBeforeWurmcoilWithTheSearchStamped(t *testing.T) {
	const id = "judged-29aa56f7-757-s1"
	const search, tatyova = "Cast Frantic Search", "Cast Tatyova, Benthic Druid from the command zone"
	var pos Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			// A private copy: loadStrength's positions are shared.
			own, err := LoadFile(p.path)
			if err != nil {
				t.Fatal(err)
			}
			pos = own
		}
	}
	if pos.ID != id {
		t.Fatalf("%s is not in %s", id, strengthDir)
	}
	isSearch := func(c protocol.CardView) bool { return c.Name == "Frantic Search" }
	var hand *protocol.ZoneView
	for i := range pos.Input.View.Seats {
		h := &pos.Input.View.Seats[i].Hand
		if j := slices.IndexFunc(h.Cards, isSearch); j >= 0 {
			hand = h
			h.Cards[j].Purpose.RefundsLands = 3
		}
	}
	if hand == nil {
		t.Fatal("no Frantic Search in hand")
	}
	plan := func(cfg heuristic.Config) []string {
		_, tr, err := heuristic.NewWithConfig(cfg).DecideTraced(context.Background(), pos.Input)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, m := range tr.Plan {
			out = append(out, m.Label)
		}
		return out
	}
	if got := plan(heuristic.DefaultConfig()); !slices.Equal(got, []string{search, tatyova}) {
		t.Errorf("the plan is %q, want the Search and then Tatyova", got)
	}
	off := heuristic.DefaultConfig()
	off.PlanLandfallTwoTurns = false
	if got := plan(off); slices.Contains(got, tatyova) {
		t.Errorf("with PlanLandfallTwoTurns off the plan is %q; the switch is not what fixes it", got)
	}

	// The window after the Search resolves, its lands untapped again. The
	// two cards it loots are left out.
	hand.Cards = slices.DeleteFunc(hand.Cards, isSearch)
	hand.Count = len(hand.Cards)
	pos.Input.Moves = slices.DeleteFunc(pos.Input.Moves, func(m legal.Move) bool { return m.Label == search })
	d, err := heuristic.New().Decide(context.Background(), pos.Input)
	if err != nil {
		t.Fatal(err)
	}
	if d.Index < 0 || pos.Input.Moves[d.Index].Label != tatyova {
		t.Errorf("after the Search the bot chose move %d (%s), want Tatyova before the land", d.Index, d.Reason)
	}
}
