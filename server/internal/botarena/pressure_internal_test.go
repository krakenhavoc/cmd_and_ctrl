package botarena

import (
	"context"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// pressure_internal_test.go is Config.Pressure (#8030).

// pressureTurn is a four-seat turn with every seat alive.
func pressureTurn(seq, round int, score []float64, threat []float64) PressureTurn {
	t := PressureTurn{
		Seq: seq, Round: round, Life: []int{40, 40, 40, 40},
		TableScore: score, Threat: threat, ThreatLife: make([]float64, 4),
		ThreatLeader: make([]int, 4),
		Attacks:      square(4), Damage: square(4), LifeLoss: square(4), Removed: square(4), Targeted: square(4),
	}
	best := 0
	for p := range score {
		if score[p] > score[best] {
			best = p
		}
	}
	t.TableLeader = best
	for me := 0; me < 4; me++ {
		lead := -1
		for o := 0; o < 4; o++ {
			if o != me && (lead < 0 || threat[o] > threat[lead]) {
				lead = o
			}
		}
		t.ThreatLeader[me] = lead
	}
	return t
}

// The watched seat is the contestant, not the chair: with the watched
// contestant in chair 2, chair 2's harm is the "watched" row. A round in
// which the other three all attacked it is a dogpile.
func TestSummarizePressureFollowsTheWatchedContestant(t *testing.T) {
	score := []float64{10, 10, 30, 10}
	t1 := pressureTurn(1, 1, score, score)
	t1.Attacks[0][2], t1.Damage[0][2] = 2, 5
	t2 := pressureTurn(2, 1, score, score)
	t2.Attacks[1][2], t2.Damage[1][2] = 1, 3
	t2.Removed[1][2] = 1
	t3 := pressureTurn(3, 1, score, score)
	t3.Attacks[3][2], t3.Damage[3][2] = 3, 6
	g := GameResult{Seed: 7, Order: []int{1, 2, 0, 3}, Winner: 0, Pressure: &PressureReport{Turns: []PressureTurn{t1, t2, t3}}}
	s := SummarizePressure([]GameResult{g}, 0, "heuristic")
	if s.Games != 1 {
		t.Fatalf("Games = %d", s.Games)
	}
	w := s.Rows[0]
	if w.Attacks != 6 || w.Damage != 14 || w.Removed != 1 || w.TableLeader != 1 {
		t.Errorf("watched row = %+v", w)
	}
	// Chair 0 won; it is two places after the watched chair 2.
	if s.Rows[2].Wins != 1 || s.Rows[0].Wins != 0 {
		t.Errorf("wins: %+v", s.Rows)
	}
	if s.Rounds != 1 || s.DogpileRounds != 1 || len(s.Dogpiles) != 1 {
		t.Fatalf("dogpiles: rounds %d, dogpile rounds %d, %+v", s.Rounds, s.DogpileRounds, s.Dogpiles)
	}
	d := s.Dogpiles[0]
	if d.Victim != "watched" || d.Attackers != 3 || d.Attacks != 6 || d.Damage != 14 || !d.Leader {
		t.Errorf("dogpile = %+v", d)
	}
	if s.AttackAtThreatLeader != 1 || s.AttackAtTableLeader != 1 {
		t.Errorf("attack shares: %v %v", s.AttackAtThreatLeader, s.AttackAtTableLeader)
	}
	if md := PressureMarkdown(s); !strings.Contains(md, "| watched | 1 | 0 | 6.0 | 14.0 |") {
		t.Errorf("markdown:\n%s", md)
	}
}

// The life-lost premium is a Threat leader's only claim when the seat
// would not lead without it.
func TestSummarizePressureCountsPremiumOnlyLeaders(t *testing.T) {
	tn := pressureTurn(1, 1, []float64{10, 10, 10, 10}, []float64{5, 6, 5, 5})
	tn.ThreatLife = []float64{0, 2, 0, 0} // seat 1 at 20 life: 6 = 4 + 2
	s := SummarizePressure([]GameResult{{Order: []int{0, 1, 2, 3}, Winner: -1, Pressure: &PressureReport{Turns: []PressureTurn{tn}}}}, 0, "w")
	if s.Pairs != 4 || s.PremiumFlips != 3 {
		t.Errorf("pairs %d, flips %d", s.Pairs, s.PremiumFlips)
	}
}

// #9048: a six-seat game (an Emperor table) is skipped and counted, not
// read through the four-seat roles, which panicked.
func TestSummarizePressureSkipsOtherSizes(t *testing.T) {
	six := PressureTurn{Attacks: square(6), Damage: square(6), LifeLoss: square(6), Removed: square(6), Targeted: square(6),
		Threat: make([]float64, 6), ThreatLife: make([]float64, 6), ThreatLeader: make([]int, 6), TableScore: make([]float64, 6), Life: make([]int, 6)}
	g := GameResult{Order: []int{4, 5, 3, 1, 2, 0}, Winner: 4, Pressure: &PressureReport{Turns: []PressureTurn{six}}}
	s := SummarizePressure([]GameResult{g}, 0, "w")
	if s.Games != 0 || s.OtherSizes != 1 {
		t.Errorf("games %d, other sizes %d; want 0 and 1", s.Games, s.OtherSizes)
	}
}

// #10048: each round, the one seat with the fewest creatures at the
// round's first turn is compared with the other three, whichever chair
// it sits in; a tied round and a record with no counts are left out.
func TestSummarizePressureNamesTheFewestCreatureSeat(t *testing.T) {
	score := []float64{10, 10, 10, 10}
	r1 := pressureTurn(1, 1, score, score)
	r1.Creatures = []int{3, 1, 4, 2}
	r1.Attacks[0][1], r1.Damage[0][1] = 1, 5
	r1b := pressureTurn(2, 1, score, score)
	r1b.Attacks[2][1], r1b.Damage[2][1] = 2, 3
	r1b.Attacks[3][0], r1b.Damage[3][0] = 1, 2
	r2 := pressureTurn(3, 2, score, score)
	r2.Creatures = []int{2, 2, 3, 3} // a tie: no fewest seat
	r2.Attacks[0][1], r2.Damage[0][1] = 1, 9
	r3 := pressureTurn(4, 3, score, score)
	r3.Creatures = []int{0, 5, 5, 5}
	r3.Attacks[1][0], r3.LifeLoss[2][0] = 1, 4
	r4 := pressureTurn(5, 4, score, score) // written before #10048: no counts
	r4.Attacks[0][1], r4.Damage[0][1] = 1, 9
	g := GameResult{Order: []int{0, 1, 2, 3}, Winner: -1, Pressure: &PressureReport{Turns: []PressureTurn{r1, r1b, r2, r3, r4}}}
	f := SummarizePressure([]GameResult{g}, 0, "w").Fewest
	// Round 1: the seat lost 8, the others 2, 0, 0. Round 3: 4 against 0.
	if f.Rounds != 2 || f.Lost != 6 || f.HitBy2 != 1 || f.OthersHitBy2 != 0 {
		t.Fatalf("fewest = %+v", f)
	}
	if want := (8 - 2.0/3) / 2; math.Abs(f.OthersLost-1.0/3) > 1e-9 || math.Abs(f.Excess-(want+2)) > 1e-9 {
		t.Errorf("others lost %v, excess %v; want 1/3 and %v", f.OthersLost, f.Excess, want+2)
	}
	if f.ExcessCI <= 0 {
		t.Errorf("ExcessCI = %v", f.ExcessCI)
	}
	s := SummarizePressure([]GameResult{g}, 0, "w")
	if md := PressureMarkdown(s); !strings.Contains(md, "Fewest-creature seat (#10048): in 2 rounds") {
		t.Errorf("markdown:\n%s", md)
	}
}

func TestFewestSeatIsTheOnlyLowest(t *testing.T) {
	for _, c := range []struct {
		in   []int
		want int
	}{{[]int{3, 1, 2, 4}, 1}, {[]int{0, 0, 2, 4}, -1}, {[]int{5, 5, 5, 4}, 3}, {nil, -1}, {[]int{1, 2, 3}, -1}} {
		if got := fewestSeat(c.in, 4); got != c.want {
			t.Errorf("fewestSeat(%v) = %d, want %d", c.in, got, c.want)
		}
	}
}

// A short real game with the switch on records each turn with both
// threat reads and some harm.
func TestPlayRecordsPressure(t *testing.T) {
	ParallelGame(t) // #10342: a lockstep game, beside the others like it
	cfg := Config{
		Seats: []SeatSpec{
			{Tier: tiers.Heuristic}, {Tier: tiers.Heuristic}, {Tier: tiers.Heuristic}, {Tier: tiers.Heuristic},
		},
		Games: 1, Seed: 8030, TurnBudget: 12, Wall: 10 * time.Minute, Lockstep: true, Pressure: true,
		Runner: aiseat.Config{BlockGrace: -1},
	}
	res, err := Play(context.Background(), cfg, cfg.Seed, nil)
	if err != nil {
		t.Fatalf("Play: %v", err)
	}
	pr := res.Pressure
	if pr == nil || len(pr.Turns) < 8 {
		t.Fatalf("Pressure = %+v", pr)
	}
	attacks, creatures := 0, 0
	for _, tn := range pr.Turns {
		if tn.TableLeader < 0 || len(tn.ThreatLeader) != 4 || len(tn.Creatures) != 4 {
			t.Errorf("turn %d not sampled: %+v", tn.Seq, tn)
		}
		for _, c := range tn.Creatures {
			creatures += c
		}
		for s := range tn.Attacks {
			for d := range tn.Attacks[s] {
				attacks += tn.Attacks[s][d]
			}
		}
	}
	if attacks == 0 {
		t.Errorf("no attack recorded in %d turns", len(pr.Turns))
	}
	if creatures == 0 {
		t.Errorf("no creature counted in %d turns", len(pr.Turns))
	}
}

func TestAttackReasonIsTheHeadOfTheReason(t *testing.T) {
	for in, want := range map[string]string{
		"":                                  "none",
		"undefended (threat ×1.32) (focus)": "undefended",
		"all-in for the kill":               "all-in for the kill",
		"lethal, unblockable":               "lethal, unblockable",
		"wide: 3 attackers":                 "wide",
	} {
		if got := attackReason(in); got != want {
			t.Errorf("attackReason(%q) = %q, want %q", in, got, want)
		}
	}
}
