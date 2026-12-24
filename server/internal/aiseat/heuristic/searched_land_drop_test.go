package heuristic_test

import (
	"context"
	"math"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// searched_land_drop_test.go — #7632: a tutor that finds only lands
// (`tutors_land_to_hand`) is this turn's land drop, in its price
// (PriceSearchedLandDrop) and in the turn plan's mana (PlanSearchedLandMana).

var (
	landTutor = protocol.PurposeView{Tutors: 1, TutorsLandToHand: 1}
	anyTutor  = protocol.PurposeView{Tutors: 1}
)

// The declared field, not the tutor, is what prices the drop, and only while
// there is one to fill.
func TestALandTutorIsPricedAsTheLandDrop(t *testing.T) {
	gain := func(ps protocol.PurposeView, played int, extra ...protocol.CardView) float64 {
		return cultivateRank(t, true, ps, played, extra) - cultivateRank(t, false, ps, played, extra)
	}
	w := heuristic.DefaultWeights()
	if got, want := gain(landTutor, 0), w.ManaSource-w.Hand+heuristic.DefaultConfig().RampPerMana; math.Abs(got-want) > 1e-9 {
		t.Errorf("the land drop adds %+.2f, want %+.2f", got, want)
	}
	for name, got := range map[string]float64{
		"land in hand":     gain(landTutor, 0, planForest(cardID(50))),
		"drop used":        gain(landTutor, 1),
		"finds any card":   gain(anyTutor, 0),
		"creature or land": gain(protocol.PurposeView{Tutors: 2}, 0),
	} {
		if got != 0 {
			t.Errorf("%s: the switch moves the price by %+.2f", name, got)
		}
	}
	// Cultivate's declared field reads as its `lands` beside `tutors` did.
	if old, now := gain(protocol.PurposeView{Lands: 1, Tutors: 1}, 0), gain(protocol.PurposeView{Lands: 1, Tutors: 1, TutorsLandToHand: 1}, 0); old != now {
		t.Errorf("Cultivate's second land adds %+.2f with the field, %+.2f without", now, old)
	}
}

// landTutorRow prices a land-finding activated row for seat 0 with four
// Forests, a six-drop in hand and `played` land drops used.
func landTutorRow(t *testing.T, on bool, ps protocol.PurposeView, played int) float64 {
	t.Helper()
	bomb := protocol.CardView{InstanceID: cardID(30), Name: "Land Bauble", TypeLine: "Artifact",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Label: "find a land", ManaCost: "{2}", Purpose: &ps}}}
	six := creature(cardID(21), 0, "Six Drop", 6, 6)
	six.ManaCost = "{4}{G}{G}"
	bf := []protocol.CardView{bomb}
	for i := range 4 {
		bf = append(bf, planForest(cardID(i+1)))
	}
	drops := func(p *protocol.PlayerView) { p.LandDropsPerTurn, p.LandsPlayedThisTurn = 1, played }
	v := newView([]protocol.PlayerView{newSeat(0, withHand(six), drops), newSeat(1)},
		withTurn(4, 0, "precombat_main"), withBattlefield(bf...))
	in := input(0, v, passMove(0), activateMove(t, 0, cardID(30), "find a land", &legal.MoveCost{Mana: "{2}"}))
	cfg := heuristic.DefaultConfig()
	cfg.PriceSearchedLandDrop = on
	return rankValue(t, heuristic.NewWithConfig(cfg), in, "find a land")
}

func TestALandTutorRowIsPricedAsTheLandDrop(t *testing.T) {
	gain := func(ps protocol.PurposeView, played int) float64 {
		return landTutorRow(t, true, ps, played) - landTutorRow(t, false, ps, played)
	}
	if got := gain(landTutor, 0); got <= 0 {
		t.Errorf("the row's land adds %+.2f, want more than nothing", got)
	}
	for name, got := range map[string]float64{
		"drop used":      gain(landTutor, 1),
		"finds any card": gain(anyTutor, 0),
		// Knight of the Reliquary's one land, declared as both.
		"lands and tutors, undeclared": gain(protocol.PurposeView{Lands: 1, Tutors: 1}, 0),
	} {
		if got != 0 {
			t.Errorf("%s: the switch moves the row by %+.2f", name, got)
		}
	}
}

// landTutorPlan is the turn plan with `forests` open, `tutors` two-mana
// searches declaring ps and a three-drop in hand.
func landTutorPlan(t *testing.T, on bool, ps protocol.PurposeView, typeLine string, forests, tutors, played int, extra ...protocol.CardView) (string, []string) {
	t.Helper()
	three := creature(cardID(21), 0, "Three Drop", 4, 4)
	three.ManaCost = "{2}{G}"
	hand := append([]protocol.CardView{three}, extra...)
	moves := []legal.Move{passMove(0), stampedCast(t, cardID(21), "Cast Three Drop", "{2}{G}")}
	for i := range tutors {
		s := spell(cardID(30+i), 0, "Land Search", "{1}{G}")
		s.TypeLine, s.Purpose = typeLine, &ps
		hand = append(hand, s)
		moves = append(moves, stampedCast(t, cardID(30+i), "Cast Land Search", "{1}{G}"))
	}
	var bf []protocol.CardView
	for i := range forests {
		bf = append(bf, planForest(cardID(i+1)))
	}
	drops := func(p *protocol.PlayerView) { p.LandDropsPerTurn, p.LandsPlayedThisTurn = 1, played }
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...), drops), newSeat(1)},
		withTurn(8, 0, "precombat_main"), withBattlefield(bf...))
	in := input(0, v, moves...)
	cfg := heuristic.DefaultConfig()
	cfg.PlanSearchedLandMana = on
	d, tr, err := heuristic.NewWithConfig(cfg).DecideTraced(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	var plan []string
	for _, m := range tr.Plan {
		if !m.Held {
			plan = append(plan, m.Label)
		}
	}
	return moveLabel(aiseat.Input{Moves: in.Moves}, d), plan
}

// judged-9dc63ca9-1312-s0: the land found pays for the rest of the turn.
// Four mana cast a two-mana search and a three-drop, the search first.
func TestThePlanCountsTheSearchedLandsMana(t *testing.T) {
	both := []string{"Cast Land Search", "Cast Three Drop"}
	for _, typeLine := range []string{"Sorcery", "Instant"} {
		if _, plan := landTutorPlan(t, false, landTutor, typeLine, 4, 1, 0); slices.Equal(plan, both) {
			t.Fatalf("%s: with the switch off the plan is already %v; this board no longer shows the problem", typeLine, plan)
		}
		if did, plan := landTutorPlan(t, true, landTutor, typeLine, 4, 1, 0); did != both[0] || !slices.Equal(plan, both) {
			t.Errorf("%s: the bot makes %q, plan %v, want %v", typeLine, did, plan, both)
		}
	}
}

// No land drop to fill, or no land for certain: the plan is what it was.
func TestThePlanCountsNoLandWithoutADropToFill(t *testing.T) {
	for name, c := range map[string]struct {
		ps      protocol.PurposeView
		forests int
		tutors  int
		played  int
		extra   []protocol.CardView
	}{
		"drop used":      {landTutor, 4, 1, 1, nil},
		"land in hand":   {landTutor, 4, 1, 0, []protocol.CardView{planForest(cardID(50))}},
		"finds any card": {anyTutor, 4, 1, 0, nil},
		"one short":      {landTutor, 3, 1, 0, nil},
	} {
		wasDid, was := landTutorPlan(t, false, c.ps, "Sorcery", c.forests, c.tutors, c.played, c.extra...)
		if did, plan := landTutorPlan(t, true, c.ps, "Sorcery", c.forests, c.tutors, c.played, c.extra...); did != wasDid || !slices.Equal(plan, was) {
			t.Errorf("%s: the switch moves the plan from %q %v to %q %v", name, wasDid, was, did, plan)
		}
	}
	// Two searches fill one drop: with five mana the second's land would
	// have to pay too (2 + 2 + 3 = 7), and with six the first's is enough.
	for forests, want := range map[int]int{5: 2, 6: 3} {
		if _, plan := landTutorPlan(t, true, landTutor, "Sorcery", forests, 2, 0); len(plan) != want {
			t.Errorf("%d Forests and two searches: the plan is %v, want %d casts", forests, plan, want)
		}
	}
}
