package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stampHand returns pos with set applied to a copy of the deciding seat's
// hand card `name`; the frozen position is left alone.
func stampHand(t *testing.T, pos Position, name string, set func(*protocol.CardView)) Position {
	t.Helper()
	found := false
	seats := append([]protocol.PlayerView(nil), pos.Input.View.Seats...)
	for i := range seats {
		if seats[i].ID != pos.Input.Seat.String() {
			continue
		}
		hand := append([]protocol.CardView(nil), seats[i].Hand.Cards...)
		for j := range hand {
			if hand[j].Name == name {
				set(&hand[j])
				found = true
			}
		}
		seats[i].Hand.Cards = hand
	}
	if !found {
		t.Fatalf("%s: no %s in hand", pos.ID, name)
	}
	pos.Input.View.Seats = seats
	return pos
}

// TestDiscardSeesTheGraveyardOnItsWindows pins #7242's
// Config.DiscardSeesGraveyard on the two judged24 windows it was written
// for. Both frozen views predated the field the price reads
// (flashback_life, Anguished Unmaking's damages_controller); bot163
// stamped it onto the frozen files, so both pass in the suite now. With the
// field a live view carries, today's heuristic makes the judge's discard,
// and with the switch off it does not.
func TestDiscardSeesTheGraveyardOnItsWindows(t *testing.T) {
	stamps := map[string]func(Position) Position{
		"judged-50945cb6-1177-s1": func(p Position) Position {
			return stampHand(t, p, "Deep Analysis", func(c *protocol.CardView) {
				c.FlashbackCost, c.FlashbackLife = "{1}{U}", 3
			})
		},
		"judged-719f0c8c-1807-s2": func(p Position) Position {
			return stampHand(t, p, "Anguished Unmaking", func(c *protocol.CardView) {
				var ps protocol.PurposeView
				if c.Purpose != nil {
					ps = *c.Purpose
				}
				ps.DamagesController = 3
				c.Purpose = &ps
			})
		},
	}
	off := heuristic.DefaultConfig()
	off.DiscardSeesGraveyard = false
	seen := 0
	for _, p := range loadStrength(t) {
		stamp, ok := stamps[p.ID]
		if !ok {
			continue
		}
		seen++
		live := []Position{stamp(p)}
		if r := Run(context.Background(), live, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s with the live field: with it on the heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
		if r := Run(context.Background(), live, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s agrees with DiscardSeesGraveyard off too; the switch is not what fixes it", r.ID)
		}
	}
	if seen != len(stamps) {
		t.Fatalf("found %d of %d #7242 positions in %s", seen, len(stamps), strengthDir)
	}
}

// handCard is the instance ID of the deciding seat's hand card `name`.
func handCard(t *testing.T, pos Position, name string) string {
	t.Helper()
	for _, s := range pos.Input.View.Seats {
		if s.ID != pos.Input.Seat.String() {
			continue
		}
		for _, c := range s.Hand.Cards {
			if c.Name == name {
				return c.InstanceID
			}
		}
	}
	t.Fatalf("%s: no %s in hand", pos.ID, name)
	return ""
}

// withHandFromGraveyard returns pos with the deciding seat's
// hand_from_graveyard set, on a copy.
func withHandFromGraveyard(pos Position, rows ...protocol.HandFromGraveyardView) Position {
	seats := append([]protocol.PlayerView(nil), pos.Input.View.Seats...)
	for i := range seats {
		if seats[i].ID == pos.Input.Seat.String() {
			seats[i].HandFromGraveyard = rows
		}
	}
	pos.Input.View.Seats = seats
	return pos
}

// TestDiscardSeesGainsOnItsWindows pins #7242's Config.DiscardSeesGains
// on three judged windows. Their frozen views predated what the price
// reads (hand_from_graveyard, Lord Windgrace's and Persist's
// declarations). bot186 stamped judged-7effab8e and judged-935cfff3 with
// the set the engine builds for their hands and boards (the Forest for
// Windgrace's −3; Overseer of the Damned and Hedron Crab for Persist), and
// with Windgrace's and Currency Converter's live row purposes, so both pass
// in the suite and stamping again here is a no-op. judged-14a6038e passes
// through #7615's DiscardKeepsScarceColor. With the fields a live view now
// carries (hand_from_graveyard_test.go in cards/effects/tests/g builds them
// from the engine), today's heuristic makes the judge's discard, and with
// the switch off it does not.
func TestDiscardSeesGainsOnItsWindows(t *testing.T) {
	reanimates := &[]protocol.TargetPurposeView{{Reanimates: true}}
	stamps := map[string]func(Position) Position{
		"judged-7effab8e-569-s1": func(p Position) Position {
			cards := append([]protocol.CardView(nil), p.Input.View.Battlefield.Cards...)
			walker := ""
			for i := range cards {
				if cards[i].Name != "Lord Windgrace" {
					continue
				}
				walker = cards[i].InstanceID
				rows := append([]protocol.ActivatedAbilityView(nil), cards[i].ActivatedAbilities...)
				ps := *rows[0].Purpose
				ps.DiscardPayoff = &protocol.DiscardPayoffView{Types: []string{"land"}, Draws: 1}
				rows[0].Purpose = &ps
				rows[1].Purpose = &protocol.PurposeView{Targets: reanimates}
				cards[i].ActivatedAbilities = rows
			}
			p.Input.View.Battlefield.Cards = cards
			return withHandFromGraveyard(p, protocol.HandFromGraveyardView{Card: handCard(t, p, "Forest"), ReturnedBy: []string{walker}})
		},
		"judged-935cfff3-971-s3": func(p Position) Position {
			p = stampHand(t, p, "Persist", func(c *protocol.CardView) { c.Purpose = &protocol.PurposeView{Targets: reanimates} })
			persist := []string{handCard(t, p, "Persist")}
			return withHandFromGraveyard(p,
				protocol.HandFromGraveyardView{Card: handCard(t, p, "Overseer of the Damned"), ReturnedBy: persist},
				protocol.HandFromGraveyardView{Card: handCard(t, p, "Hedron Crab"), ReturnedBy: persist})
		},
		"judged-14a6038e-1834-s1": func(p Position) Position {
			return withHandFromGraveyard(p, protocol.HandFromGraveyardView{Card: handCard(t, p, "Forest"), Playable: true})
		},
	}
	// #7615's DiscardKeepsScarceColor answers judged-14a6038e too, so it is
	// off on both sides of the comparison.
	on := heuristic.DefaultConfig()
	on.DiscardKeepsScarceColor = false
	off := on
	off.DiscardSeesGains = false
	// #6765 prices a land the bot can replay too (discard_land_first.go).
	off.DiscardLandBeforeDrop = false
	seen := 0
	for _, p := range loadStrength(t) {
		stamp, ok := stamps[p.ID]
		if !ok {
			continue
		}
		seen++
		live := []Position{stamp(p)}
		if r := Run(context.Background(), live, heuristic.NewWithConfig(on), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s with the live fields: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
		if r := Run(context.Background(), live, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s agrees with DiscardSeesGains off too; the switch is not what fixes it", r.ID)
		}
	}
	if seen != len(stamps) {
		t.Fatalf("found %d of %d #7242 positions in %s", seen, len(stamps), strengthDir)
	}
}

// TestDiscardSeesUncastableOnItsWindows: the two windows
// Config.DiscardSeesUncastable fixes miss again with it off (the strength
// suite itself holds them with it on).
func TestDiscardSeesUncastableOnItsWindows(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.DiscardSeesUncastable = false
	seen := 0
	for _, p := range loadStrength(t) {
		if p.ID != "judged-520d49c6-507-s1" && p.ID != "judged-e772f1dc-2289-s3" {
			continue
		}
		seen++
		one := []Position{p}
		if r := Run(context.Background(), one, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
		if r := Run(context.Background(), one, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s agrees with DiscardSeesUncastable off too; the switch is not what fixes it", r.ID)
		}
	}
	if seen != 2 {
		t.Fatalf("found %d of 2 positions in %s", seen, strengthDir)
	}
}

// TestDiscardSeesDeadCardsOnItsWindows: the four windows
// Config.DiscardSeesDeadCards was written for pass with it on and miss
// with it off. Two frozen views predate what the price reads (Kaervek's
// damage_is_cast_mv, Brightstone Ritual's mana_counted) and stay known
// misses, so they are asked with the field a live view now carries.
func TestDiscardSeesDeadCardsOnItsWindows(t *testing.T) {
	asIs := func(p Position) Position { return p }
	windows := map[string]func(Position) Position{
		"judged-7833f2c6-658-s2":  asIs,
		"judged-d32a21ac-1795-s0": asIs,
		"judged-3f43e1c9-1821-s0": func(p Position) Position {
			return stampHand(t, p, "Brightstone Ritual", func(c *protocol.CardView) {
				ps := *c.Purpose
				ps.ManaCounted, ps.ManaCountSubtype = "creatures_of_subtype", "Goblin"
				c.Purpose = &ps
			})
		},
		"judged-da80e21d-2070-s3": func(p Position) Position {
			cards := append([]protocol.CardView(nil), p.Input.View.Battlefield.Cards...)
			for i := range cards {
				if cards[i].Name == "Kaervek the Merciless" {
					rows := append([]protocol.AbilityRowView(nil), cards[i].AbilityRows...)
					rows[0].Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{DamageIsCastMV: true}}}
					cards[i].AbilityRows = rows
				}
			}
			p.Input.View.Battlefield.Cards = cards
			return p
		},
	}
	off := heuristic.DefaultConfig()
	off.DiscardSeesDeadCards = false
	seen := 0
	for _, p := range loadStrength(t) {
		stamp, ok := windows[p.ID]
		if !ok {
			continue
		}
		seen++
		one := []Position{stamp(p)}
		if r := Run(context.Background(), one, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
		if r := Run(context.Background(), one, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s agrees with DiscardSeesDeadCards off too; the switch is not what fixes it", r.ID)
		}
	}
	if seen != len(windows) {
		t.Fatalf("found %d of %d positions in %s", seen, len(windows), strengthDir)
	}
}

// TestDiscardSeesIncarnationOnItsWindows pins #7242's
// Config.DiscardSeesIncarnation on the two Anger windows. Their frozen
// views predated Anger's declaration (#7141's graveyard_team_with and
// #8057's graveyard_team_keyword); bot220 stamped the live card's purpose
// onto them, so both pass in the suite. In judged-42c4382e-1797-s0 the bot
// controls a Mountain, so Anger in the graveyard gives the team haste at
// once; in judged-7edd50c5-1208-s2 it controls none yet, and neither card
// in hand has red to be cast with. With the switch off both miss again.
func TestDiscardSeesIncarnationOnItsWindows(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.DiscardSeesIncarnation = false
	ids := map[string]bool{"judged-42c4382e-1797-s0": true, "judged-7edd50c5-1208-s2": true}
	seen := 0
	for _, p := range loadStrength(t) {
		if !ids[p.ID] {
			continue
		}
		seen++
		handCard(t, p, "Anger")
		one := []Position{p}
		if r := Run(context.Background(), one, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
		}
		if r := Run(context.Background(), one, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s agrees with DiscardSeesIncarnation off too; the switch is not what fixes it", r.ID)
		}
	}
	if seen != len(ids) {
		t.Fatalf("found %d of %d #7242 positions in %s", seen, len(ids), strengthDir)
	}
}
