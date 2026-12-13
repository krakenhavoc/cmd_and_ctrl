package botarena

import (
	"context"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// strength_internal_test.go pins the strength report's arithmetic and
// its seating (#3615).

func TestStrengthSeatsAlternateAndSwap(t *testing.T) {
	sc := StrengthConfig{
		Current:  SeatSpec{Tier: tiers.Heuristic},
		Baseline: SeatSpec{Tier: tiers.Heuristic, Variant: VariantPinned},
		Tables:   [][]string{{"a", "b", "c", "d"}},
	}
	for _, swapped := range []bool{false, true} {
		seats := strengthSeats(sc, 0, swapped)
		for k, s := range seats {
			wantCur := (k%2 == 0) != swapped
			if (s.Name == StrengthCurrent) != wantCur {
				t.Errorf("swapped=%v chair %d is %s", swapped, k, s.Name)
			}
			if s.Deck != sc.Tables[0][k] {
				t.Errorf("swapped=%v chair %d plays %q, want %q", swapped, k, s.Deck, sc.Tables[0][k])
			}
			if s.Name == StrengthBaseline && s.Variant != VariantPinned {
				t.Errorf("baseline chair %d is %+v", k, s)
			}
		}
	}
	if d := strengthSeats(StrengthConfig{Tables: [][]string{{"battle", "x"}}}, 0, false)[0].Deck; d != "" {
		t.Errorf("\"battle\" should seat the synthetic deck, got %q", d)
	}
}

func TestStrengthSummaryCountsGamesPairsAndDecks(t *testing.T) {
	sc := StrengthConfig{
		Current:  SeatSpec{Tier: tiers.Heuristic},
		Baseline: SeatSpec{Tier: tiers.Heuristic, Variant: VariantPinned},
		Tables:   [][]string{{"a", "b", "c", "d"}},
		Seeds:    3,
		Seed:     10,
	}
	g := func(seed uint64, swapped bool, winner, deck string) StrengthGame {
		cur, base := []string{"a", "c"}, []string{"b", "d"}
		if swapped {
			cur, base = base, cur
		}
		return StrengthGame{Seed: seed, Swapped: swapped, Winner: winner, WinnerDeck: deck, Turns: 10, CurrentDecks: cur, BaselineDecks: base}
	}
	rep := summariseStrength(sc, []StrengthGame{
		g(10, false, StrengthCurrent, "a"), g(10, true, StrengthCurrent, "b"), // both current
		g(11, false, StrengthCurrent, "c"), g(11, true, StrengthBaseline, "c"), // split
		g(12, false, "", ""), g(12, true, StrengthBaseline, "a"), // with a draw
	})
	if rep.Total.Games != 6 || rep.Total.Current != 3 || rep.Total.Baseline != 2 || rep.Total.Draws != 1 {
		t.Fatalf("total %+v", rep.Total)
	}
	if rep.Pairs != (Pairs{BothCurrent: 1, Mirror: 1, WithDraw: 1}) {
		t.Errorf("pairs %+v", rep.Pairs)
	}
	var a DeckSide
	for _, d := range rep.ByDeck {
		if d.Deck == "a" {
			a = d
		}
	}
	if a.Held != 3 || a.CurrentWins != 1 || a.BaselineWins != 1 {
		t.Errorf("deck a %+v", a)
	}
	md := rep.Markdown()
	for _, want := range []string{"current wins", "Elo", "pairs", "no difference detectable"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown lacks %q:\n%s", want, md)
		}
	}
}

func TestStrengthEloAndVerdict(t *testing.T) {
	even := Side{Games: 100, Current: 50, Baseline: 50}
	if d, lo, hi := even.Elo(); d != 0 || lo >= 0 || hi <= 0 || math.Abs(lo+hi) > 1e-9 {
		t.Errorf("even Elo %v (%v, %v)", d, lo, hi)
	}
	if v := even.Verdict(); v != "no difference detectable" {
		t.Errorf("even verdict %q", v)
	}
	// 75% is +191 Elo: 400·log10(3).
	if d, _, _ := (Side{Current: 75, Baseline: 25}).Elo(); math.Abs(d-400*math.Log10(3)) > 1e-9 {
		t.Errorf("75%% is %v Elo", d)
	}
	if v := (Side{Current: 80, Baseline: 20}).Verdict(); v != "stronger" {
		t.Errorf("80/20 verdict %q", v)
	}
	weak := StrengthReport{Total: Side{Games: 100, Current: 20, Baseline: 80}}
	if !weak.Regressed() {
		t.Error("20/80 should read as a regression")
	}
	if (StrengthReport{Total: even}).Regressed() {
		t.Error("50/50 is not a regression")
	}
	// 20/80 is −241 Elo: past a 100-point threshold, short of a 300-point one.
	if !weak.RegressedBy(0) || !weak.RegressedBy(100) || weak.RegressedBy(300) {
		t.Error("20/80 against thresholds 0, 100 and 300")
	}
	// 40/60 over 300 games is significant (the interval tops out near
	// 45.6%) but only −70 Elo: a regression, not past a 100-point floor.
	mild := StrengthReport{Total: Side{Games: 300, Current: 120, Baseline: 180}}
	if !mild.Regressed() || mild.RegressedBy(100) {
		t.Errorf("120/180: Regressed %v, RegressedBy(100) %v", mild.Regressed(), mild.RegressedBy(100))
	}
	if (StrengthReport{Total: even}).RegressedBy(0) {
		t.Error("50/50 is not a regression at any threshold")
	}
	if d, _, _ := (Side{Current: 5}).Elo(); !math.IsInf(d, 1) {
		t.Errorf("all wins should be +Inf Elo, got %v", d)
	}
}

func TestRunStrengthRefusesAnOddTable(t *testing.T) {
	_, err := RunStrength(context.Background(), StrengthConfig{Tables: [][]string{{"a", "b", "c"}}, Seeds: 1})
	if err == nil || !strings.Contains(err.Error(), "even") {
		t.Fatalf("an odd table was accepted: %v", err)
	}
}

// TestPinnedAgainstItselfIsAMirror plays one synthetic deal twice with
// the pinned heuristic on both sides. Lockstep games of one policy are
// deterministic, so the two seatings must be mirror images: the same
// chair wins both, which is one win for each side. It is the harness's
// own A/A test; a whole game, so it runs with the nightly's game tests.
func TestPinnedAgainstItselfIsAMirror(t *testing.T) {
	if os.Getenv("AISEAT_GAME_TESTS") == "" {
		t.Skip("whole-game test: set AISEAT_GAME_TESTS=1 to run (the nightly does)")
	}
	pin := SeatSpec{Tier: tiers.Heuristic, Variant: VariantPinned}
	rep, err := RunStrength(context.Background(), StrengthConfig{
		Current:  pin,
		Baseline: pin,
		Tables:   [][]string{{"battle", "battle", "battle", "battle"}},
		Seeds:    1,
		Seed:     3615,
		Parallel: 2,
		Base:     Config{TurnBudget: 40},
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Total.Current != rep.Total.Baseline || rep.Pairs.BothCurrent+rep.Pairs.BothBaseline != 0 {
		t.Fatalf("pinned vs pinned is not a mirror: %+v, pairs %+v", rep.Total, rep.Pairs)
	}
}
