package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// issue6719OutcomeSwitches turns off the switch that fixes each of #6719's
// windows pick_by_outcome.go answers.
var issue6719OutcomeSwitches = map[string]func(*heuristic.Config){
	// Grasp of Fate takes the untapped blocker in front of a seat on 1.
	"judged-5ca70239-1332-s2": func(c *heuristic.Config) { c.PickByOutcome = false },
	// The -1/-1 counter goes on Atraxa, not on a Bird the bot goaded.
	"judged-be2a9f7d-1415-s1": func(c *heuristic.Config) { c.PickByOutcome = false },
	// Tarmogoyf Nest on a land is worth more than a Mind Stone.
	"judged-d8a76f65-595-s1": func(c *heuristic.Config) { c.PriceLandAuras = false },
	// Path to Exile is not spent in response to a Skullclamp's Equip.
	"judged-2c442c5b-324-s0": func(c *heuristic.Config) { c.HoldThroughEquip = false },
}

// TestPicksByOutcomeOnTheirWindows pins Config.PickByOutcome,
// PriceLandAuras and HoldThroughEquip (#6719): each position is answered
// as judged today and missed with its switch off.
func TestPicksByOutcomeOnTheirWindows(t *testing.T) {
	seen := 0
	for _, p := range loadStrength(t) {
		off, ok := issue6719OutcomeSwitches[p.ID]
		if !ok {
			continue
		}
		seen++
		cfg := heuristic.DefaultConfig()
		off(&cfg)
		if r := Run(context.Background(), []Position{p}, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
		}
		if r := Run(context.Background(), []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s: with its switch off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
	if seen != len(issue6719OutcomeSwitches) {
		t.Fatalf("found %d of the %d positions in %s", seen, len(issue6719OutcomeSwitches), strengthDir)
	}
}

// TestAnEquipThatMattersReleasesHeldRemoval is HoldThroughEquip's other
// half, on judged-2c442c5b-324-s0's board: Path to Exile still answers the
// Equip when the Equipment would shield the creature, and removal that
// kills still answers a Skullclamp, whose owner draws when it dies.
func TestAnEquipThatMattersReleasesHeldRemoval(t *testing.T) {
	var base *Position
	for _, p := range loadStrength(t) {
		if p.ID == "judged-2c442c5b-324-s0" {
			base = &p
			break
		}
	}
	if base == nil {
		t.Fatal("judged-2c442c5b-324-s0 is not in the suite")
	}
	const cast = "Cast Path to Exile targeting Welcoming Vampire"
	for name, stamp := range map[string]func(Position) Position{
		"the Equipment gives shroud": func(p Position) Position {
			cards := append([]protocol.CardView(nil), p.Input.View.Battlefield.Cards...)
			for i := range cards {
				if cards[i].Name == "Skullclamp" {
					cards[i].AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Attached creature has haste and shroud."}}
				}
			}
			p.Input.View.Battlefield.Cards = cards
			return p
		},
		"the removal does not exile": func(p Position) Position {
			return stampHand(t, p, "Path to Exile", func(c *protocol.CardView) {
				ps := *c.Purpose
				ps.RemovesByExile = false
				c.Purpose = &ps
			})
		},
	} {
		r := Run(context.Background(), []Position{stamp(*base)}, heuristic.New(), RunOptions{}).Results[0]
		if r.Label != cast {
			t.Errorf("%s: chose %q, want %q", name, r.Label, cast)
		}
	}
}

// TestPicksByOutcomeReadTheBoard changes the one fact each of
// PickByOutcome's rules reads, and expects the judged pick to go with it.
func TestPicksByOutcomeReadTheBoard(t *testing.T) {
	for id, set := range map[string]func(*protocol.CardView){
		// A Bird nobody goaded may attack the bot, so its power counts.
		"judged-be2a9f7d-1415-s1": func(c *protocol.CardView) { c.GoadedBy, c.Goaders = "", nil },
		// The blocker in front of the seat on 1 is tapped already.
		"judged-5ca70239-1332-s2": func(c *protocol.CardView) {
			if c.Name == "Teval, Arbiter of Virtue" {
				c.Tapped = true
			}
		},
	} {
		found := false
		for _, p := range loadStrength(t) {
			if p.ID != id {
				continue
			}
			found = true
			cards := append([]protocol.CardView(nil), p.Input.View.Battlefield.Cards...)
			for i := range cards {
				set(&cards[i])
			}
			p.Input.View.Battlefield.Cards = cards
			if r := Run(context.Background(), []Position{p}, heuristic.New(), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
				t.Errorf("%s: still chose %q", id, r.Label)
			}
		}
		if !found {
			t.Errorf("%s is not in the suite", id)
		}
	}
}

// TestEnteredPowerDamageOnPyrogoyfsWindow is judged-433816ea-1059-s2 on a
// view a live game sends. The frozen one predates damage_is_entered_power,
// so the position stays a known miss. With the field, Pyrogoyf's 5 damage
// goes at Gonti, a 5/5 commander it kills; not when Gonti is a 5/6, and not
// with Config.PickByOutcome off.
func TestEnteredPowerDamageOnPyrogoyfsWindow(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.PickByOutcome = false
	for _, tc := range []struct {
		name      string
		cfg       heuristic.Config
		toughness int
		agree     bool
	}{
		{"the damage kills", heuristic.DefaultConfig(), 5, true},
		{"the damage does not kill", heuristic.DefaultConfig(), 6, false},
		{"the switch is off", off, 5, false},
	} {
		seen := false
		for _, p := range loadStrength(t) {
			if p.ID != "judged-433816ea-1059-s2" {
				continue
			}
			seen = true
			cards := append([]protocol.CardView(nil), p.Input.View.Battlefield.Cards...)
			for i := range cards {
				switch cards[i].Name {
				case "Gonti, Canny Acquisitor":
					cards[i].Toughness = tc.toughness
				case "Pyrogoyf":
					rows := append([]protocol.AbilityRowView(nil), cards[i].AbilityRows...)
					for j := range rows {
						if rows[j].Kind == "triggered" {
							rows[j].Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{DamageIsEnteredPower: true}}}
						}
					}
					cards[i].AbilityRows = rows
				}
			}
			p.Input.View.Battlefield.Cards = cards
			r := Run(context.Background(), []Position{p}, heuristic.NewWithConfig(tc.cfg), RunOptions{}).Results[0]
			if (r.Outcome == OutcomeAgree) != tc.agree {
				t.Errorf("%s: chose %q", tc.name, r.Label)
			}
		}
		if !seen {
			t.Fatal("judged-433816ea-1059-s2 is not in the suite")
		}
	}
}
