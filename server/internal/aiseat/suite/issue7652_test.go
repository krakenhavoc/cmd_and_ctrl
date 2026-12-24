package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// issue7652Position is a private copy of a strength position, so a test can
// stamp what a live view carries now on it.
func issue7652Position(t *testing.T, id string) Position {
	t.Helper()
	for _, p := range loadStrength(t) {
		if p.ID == id {
			own, err := LoadFile(p.path)
			if err != nil {
				t.Fatal(err)
			}
			return own
		}
	}
	t.Fatalf("%s is not in %s", id, strengthDir)
	return Position{}
}

func agrees7652(pos Position, cfg heuristic.Config) (bool, string) {
	r := Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
	return r.Outcome == OutcomeAgree, r.Label + " (" + r.Reason + ")"
}

// check7652 wants pos met with today's heuristic and missed with off.
func check7652(t *testing.T, pos Position, off func(*heuristic.Config)) {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	if ok, chose := agrees7652(pos, cfg); !ok {
		t.Errorf("%s: today's heuristic chose %s", pos.ID, chose)
	}
	off(&cfg)
	if ok, _ := agrees7652(pos, cfg); ok {
		t.Errorf("%s: with the switch off it still agrees; the switch is not what fixes it", pos.ID)
	}
}

// TestLandLootPositions7652 pins the windows Config.LandLootBeforeDrop
// fixes: Lord Windgrace's +2 throws a land the bot does not need for two
// cards, before the land drop.
func TestLandLootPositions7652(t *testing.T) {
	for _, id := range []string{
		"judged-21e40024-1483-s0", "judged-63060be7-1513-s3",
		"judged-17abae7f-2057-s0", "judged-54012eb0-1554-s2",
	} {
		check7652(t, issue7652Position(t, id), func(c *heuristic.Config) { c.LandLootBeforeDrop = false })
	}
}

// TestLilianaPositions7652WithTheSweepStamped is judged37's two Liliana,
// Dreadhorde General windows. Their frozen views predate the sweep her −9
// declares (#7399), so as captured they stay known misses. With the row as
// the server sends it now, the bot takes the −9 in both.
func TestLilianaPositions7652WithTheSweepStamped(t *testing.T) {
	for _, id := range []string{"judged-3fdbfb9d-2062-s0", "judged-a1378976-1649-s1"} {
		pos := issue7652Position(t, id)
		stamped := 0
		cards := pos.Input.View.Battlefield.Cards
		for i := range cards {
			for j := range cards[i].ActivatedAbilities {
				if a := &cards[i].ActivatedAbilities[j]; cards[i].Name == "Liliana, Dreadhorde General" && a.Index == 2 {
					a.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "all_permanents", How: "sacrifice",
						OpponentsOnly: true, Partial: true, KeepsOneOfEachType: true}}
					stamped++
				}
			}
		}
		if stamped != 1 {
			t.Fatalf("%s: stamped %d rows, want 1", id, stamped)
		}
		if ok, chose := agrees7652(pos, heuristic.DefaultConfig()); !ok {
			t.Errorf("%s: today's heuristic chose %s", id, chose)
		}
	}
}

// TestGristPosition7652WithTheRowStamped is the Grist, the Hunger Tide
// window. Its frozen view predates the payoff her −2 declares (#7081), so
// as captured it stays a known miss. With the row as the server sends it
// now, Config.PriceLandingSacrifice casts her over Trading Post, to
// destroy the 10/10 Korvold.
func TestGristPosition7652WithTheRowStamped(t *testing.T) {
	pos := issue7652Position(t, "judged-109f5595-1488-s2")
	stamped := 0
	for s := range pos.Input.View.Seats {
		hand := pos.Input.View.Seats[s].Hand.Cards
		for i := range hand {
			if hand[i].Name != "Grist, the Hunger Tide" {
				continue
			}
			hand[i].AbilityRows[1].Purpose = &protocol.PurposeView{SacrificePayoff: &protocol.SacrificePayoffView{DestroysCreatureOrPlaneswalker: true}}
			stamped++
		}
	}
	if stamped != 1 {
		t.Fatalf("stamped %d cards, want 1", stamped)
	}
	check7652(t, pos, func(c *heuristic.Config) { c.PriceLandingSacrifice = false })
}
