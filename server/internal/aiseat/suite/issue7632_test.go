package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestCastableRampOnItsWindows: each #7632 window agrees with today's
// heuristic and misses with its one switch off.
func TestCastableRampOnItsWindows(t *testing.T) {
	offs := map[string]func(*heuristic.Config){
		"judged-bac9e9cc-1405-s0": func(c *heuristic.Config) { c.IdleRockKeepsPayable = false },
		"judged-8055d270-2764-s3": func(c *heuristic.Config) { c.AnimateNeedsUntapped = false },
		"judged-893461d7-647-s2":  func(c *heuristic.Config) { c.PriceSearchedLandDrop = false },
		"judged-736069b1-540-s2":  func(c *heuristic.Config) { c.IdleRockKeepsPayable = false },
		"judged-f1de7fdc-1591-s2": func(c *heuristic.Config) { c.AnimateNeedsUntapped = false },
		"judged-9dc63ca9-1312-s0": func(c *heuristic.Config) { c.PlanSearchedLandMana = false },
		"judged-052c330a-1621-s3": func(c *heuristic.Config) { c.IdleRockSurvivesEntry = false },
	}
	seen := 0
	for _, p := range loadStrength(t) {
		off, ok := offs[p.ID]
		if !ok {
			continue
		}
		seen++
		one := []Position{p}
		if r := Run(context.Background(), one, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
		cfg := heuristic.DefaultConfig()
		off(&cfg)
		if r := Run(context.Background(), one, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s agrees with its switch off too; the switch is not what fixes it", r.ID)
		}
	}
	if seen != len(offs) {
		t.Fatalf("found %d of %d #7632 positions in %s", seen, len(offs), strengthDir)
	}
}

// TestFarseekCountsObNixilisOnALiveView: judged-e4d27b79-1549-s3 stays a
// known miss because its frozen Ob Nixilis, the Fallen declares no landfall
// payoff. With the three counters the catalog now declares, Farseek is cast
// over Druid Class.
func TestFarseekCountsObNixilisOnALiveView(t *testing.T) {
	for _, p := range loadStrength(t) {
		if p.ID != "judged-e4d27b79-1549-s3" {
			continue
		}
		cards := append([]protocol.CardView(nil), p.Input.View.Battlefield.Cards...)
		stamped := false
		for i := range cards {
			if cards[i].Name != "Ob Nixilis, the Fallen" {
				continue
			}
			rows := append([]protocol.AbilityRowView(nil), cards[i].AbilityRows...)
			for j := range rows {
				if rows[j].Kind == "triggered" {
					rows[j].Purpose = &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{Counters: 3}}
					stamped = true
				}
			}
			cards[i].AbilityRows = rows
		}
		if !stamped {
			t.Fatal("no Ob Nixilis landfall row on the frozen battlefield")
		}
		p.Input.View.Battlefield.Cards = cards
		if r := Run(context.Background(), []Position{p}, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s with the live field: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
		return
	}
	t.Fatal("position not found")
}

// TestSylvanScryingNeedsTheDeclaredLand: judged-9dc63ca9-1312-s0's view was
// frozen before `tutors_land_to_hand`, and Sylvan Scrying now carries it, as a
// live view does. Without it nothing says the search finds a land, and the
// plan casts Harrow.
func TestSylvanScryingNeedsTheDeclaredLand(t *testing.T) {
	for _, p := range loadStrength(t) {
		if p.ID != "judged-9dc63ca9-1312-s0" {
			continue
		}
		seats := append([]protocol.PlayerView(nil), p.Input.View.Seats...)
		hand := append([]protocol.CardView(nil), seats[0].Hand.Cards...)
		cleared := false
		for i := range hand {
			if hand[i].Name == "Sylvan Scrying" && hand[i].Purpose != nil && hand[i].Purpose.TutorsLandToHand == 1 {
				hand[i].Purpose = &protocol.PurposeView{Tutors: 1}
				cleared = true
			}
		}
		if !cleared {
			t.Fatal("no Sylvan Scrying declaring tutors_land_to_hand in the frozen hand")
		}
		seats[0].Hand.Cards = hand
		p.Input.View.Seats = seats
		if r := Run(context.Background(), []Position{p}, heuristic.New(), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s agrees without the field too: it chose %q (%s)", r.ID, r.Label, r.Reason)
		}
		return
	}
	t.Fatal("position not found")
}
