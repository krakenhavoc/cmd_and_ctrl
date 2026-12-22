package game

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// recruitOrderBoard is a random candidate list for the generic recruit:
// several candidates per permanent, every key the generic order reads,
// and (with `plain` high) long runs of candidates the keys above the
// hand's demand cannot tell apart, which is where the demand re-buckets.
func recruitOrderBoard(r *rand.Rand) []tapSource {
	colors := []string{"W", "U", "B", "R", "G", "C"}
	n := 1 + r.IntN(48)
	perms := make([]uuid.UUID, 1+r.IntN(n))
	for i := range perms {
		perms[i] = uuid.New()
	}
	rare := 2 + r.IntN(30) // a flag is set one time in `rare`
	flag := func() bool { return r.IntN(rare) == 0 }
	small := func(k int) int {
		if flag() {
			return r.IntN(k)
		}
		return 0
	}
	srcs := make([]tapSource, n)
	for i := range srcs {
		var slots []ProducedManaEntry
		for k := 0; k < 1+r.IntN(3); k++ {
			var opts []string
			if r.IntN(3) == 0 {
				for _, c := range colors {
					if r.IntN(3) == 0 {
						opts = append(opts, c)
					}
				}
			}
			if len(opts) == 0 {
				opts = []string{colors[r.IntN(len(colors))]}
			}
			slots = append(slots, ProducedManaEntry{Options: opts})
		}
		srcs[i] = tapSource{
			CardID:             perms[r.IntN(len(perms))],
			Slots:              slots,
			TriggerSlots:       min(small(2), len(slots)-1),
			Frozen:             flag(),
			Sacrifices:         flag(),
			SacrificesCreature: flag(),
			Wanted:             flag(),
			RiderRank:          int8(small(3) - small(2)),
			Restricted:         flag(),
			ReadsColor:         flag(),
			LeavesHand:         flag(),
			GrantedCreature:    flag(),
			FreeOncePerTurn:    flag(),
			Pain:               small(2),
			Table:              flag(),
			Energy:             small(2),
			HandDemand:         small(3),
			Keep:               int8(small(3)),
			Doomed:             flag(),
		}
	}
	return srcs
}

func recruitOrderNeeds(r *rand.Rand) []handNeed {
	var needs []handNeed
	for k := r.IntN(6); k > 0; k-- {
		var n handNeed
		for c := range n.pips {
			if r.IntN(3) == 0 {
				n.pips[c] = 1 + r.IntN(3)
			}
		}
		n.mv = r.IntN(9) - 1
		needs = append(needs, n)
	}
	return needs
}

// TestGenericRecruitOrderAsSort checks genericRecruitOrder (#7126)
// against stampScarceDemand and orderUnusedByGenericPreference, which it
// stands in for, pick after pick of one recruit: the same HandDemand on
// every candidate and the same order, as candidates are spent and the
// plan grows.
func TestGenericRecruitOrderAsSort(t *testing.T) {
	r := rand.New(rand.NewPCG(144000, 7126))
	for trial := 0; trial < 3000; trial++ {
		srcs := recruitOrderBoard(r)
		used := make([]bool, len(srcs))
		var plan tapPlan
		for i := range srcs {
			if r.IntN(5) == 0 {
				used[i] = true
				plan = append(plan, srcs[i].plannedEntry())
			}
		}
		if r.IntN(4) == 0 {
			plan = append(plan, plannedTap{CardID: uuid.New()}) // floating mana's entry: no candidate
		}
		needs := recruitOrderNeeds(r)
		want := slices.Clone(srcs)
		got := slices.Clone(srcs)
		o := newGenericRecruitOrder(got)
		for step := 0; ; step++ {
			deficit := r.IntN(8)
			stampScarceDemand(want, used, plan, needs, deficit)
			wantOrder := orderUnusedByGenericPreference(want, used)
			o.stamp(got, used, plan, needs, deficit)
			gotOrder := o.order(got, used)
			for i := range want {
				if want[i].HandDemand != got[i].HandDemand {
					t.Fatalf("trial %d step %d: candidate %d HandDemand %d, want %d", trial, step, i, got[i].HandDemand, want[i].HandDemand)
				}
			}
			if !slices.Equal(gotOrder, wantOrder) {
				t.Fatalf("trial %d step %d: order %v, want %v", trial, step, gotOrder, wantOrder)
			}
			if len(wantOrder) == 0 {
				break
			}
			pick := wantOrder[r.IntN(len(wantOrder))]
			used[pick] = true
			plan = append(plan, want[pick].plannedEntry())
		}
	}
}

// TestRecruitGenericAsBefore runs the whole generic recruit on random
// boards with recruitSortOnce on and off: the same answer, the same
// plan, the same sources spent and the same pain budget left, and the
// same HandDemand stamped on every candidate.
func TestRecruitGenericAsBefore(t *testing.T) {
	defer func() { recruitSortOnce = true }()
	r := rand.New(rand.NewPCG(144001, 7126))
	type result struct {
		ok       bool
		used     []bool
		consumed [][]bool
		plan     tapPlan
		pain     spendBudget
		demand   []int
	}
	run := func(on bool, srcs []tapSource, used []bool, plan tapPlan, need int, pain spendBudget, any bool, needs []handNeed) result {
		recruitSortOnce = on
		srcs = slices.Clone(srcs)
		used = slices.Clone(used)
		plan = slices.Clone(plan)
		consumed := make([][]bool, len(srcs))
		for i := range srcs {
			consumed[i] = make([]bool, len(srcs[i].Slots))
			for k := range consumed[i] {
				consumed[i][k] = used[i] && k%2 == 0
			}
		}
		ok := recruitGeneric(srcs, used, consumed, &plan, need, &pain, any, nil, needs)
		res := result{ok: ok, used: used, consumed: consumed, plan: plan, pain: pain}
		for _, s := range srcs {
			res.demand = append(res.demand, s.HandDemand)
		}
		return res
	}
	found, failed := 0, 0
	for trial := 0; trial < 4000; trial++ {
		srcs := recruitOrderBoard(r)
		used := make([]bool, len(srcs))
		var plan tapPlan
		for i := range srcs {
			if r.IntN(6) == 0 && !plan.hasCard(srcs[i].CardID) {
				used[i] = true
				plan = append(plan, srcs[i].plannedEntry())
			}
		}
		needs := recruitOrderNeeds(r)
		if r.IntN(8) == 0 {
			needs = nil
		}
		need := r.IntN(len(srcs) + 3)
		pain := spendBudget{life: r.IntN(4), energy: r.IntN(3)}
		any := r.IntN(2) == 0
		off := run(false, srcs, used, plan, need, pain, any, needs)
		on := run(true, srcs, used, plan, need, pain, any, needs)
		if !reflect.DeepEqual(on, off) {
			t.Fatalf("trial %d: with the order sorted once\n%+v\nwant\n%+v", trial, on, off)
		}
		if on.ok {
			found++
		} else {
			failed++
		}
	}
	if found < 500 || failed < 500 {
		t.Fatalf("boards too one-sided to compare: %d recruits paid, %d did not", found, failed)
	}
}

// BenchmarkPay7RecruitGeneric is one generic recruit that reads the
// hand on a 40-land board (#7126): a {12} with two green cards and a
// blue one waiting, so every pick re-stamps the demand.
func BenchmarkPay7RecruitGeneric(b *testing.B) {
	var srcs []tapSource
	for i := 0; i < 40; i++ {
		c := []string{"G", "U", "B", "C"}[i%4]
		id := uuid.New()
		srcs = append(srcs, tapSource{CardID: id, Ref: "land", Slots: []ProducedManaEntry{{Options: []string{c}}}})
		if i%5 == 0 { // a land with a second ability
			srcs = append(srcs, tapSource{CardID: id, Ref: "pain", Slots: []ProducedManaEntry{{Options: []string{"R"}}}, Pain: 1})
		}
	}
	needs := []handNeed{{pips: [5]int{0, 0, 0, 0, 2}, mv: 4}, {pips: [5]int{0, 2, 0, 0, 0}, mv: 3}, {pips: [5]int{0, 0, 1, 0, 1}, mv: 5}}
	for _, on := range []bool{false, true} {
		name := "scan"
		if on {
			name = "sortOnce"
		}
		b.Run(name, func(b *testing.B) {
			recruitSortOnce = on
			defer func() { recruitSortOnce = true }()
			b.ReportAllocs()
			for b.Loop() {
				s := slices.Clone(srcs)
				used := make([]bool, len(s))
				consumed := make([][]bool, len(s))
				for i := range s {
					consumed[i] = make([]bool, len(s[i].Slots))
				}
				var plan tapPlan
				pain := spendBudget{life: 2}
				if !recruitGeneric(s, used, consumed, &plan, 12, &pain, false, nil, needs) {
					b.Fatal("no plan")
				}
			}
		})
	}
}
