package heuristic

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// perf_board_internal_test.go pins #7962's second cut on two frozen
// crowded boards from bot games:
//
//   - perf7962-token-blocks: 1,057 blocks on offer, turn 9 of a table of two
//     token decks. The window took 7 to 8 seconds.
//   - perf7962-haste-moves: a precombat main with 37 moves, most of them
//     haste Equipment. It took 6 seconds.
//
// The work is counted as allocations, which do not depend on the machine:
// each cost cut allocated in step with its time.

var perfBoards = []struct {
	name, label, reason string
	allocs              float64
}{
	// 578,000 allocations; 17.6 million before the cut.
	{"perf7962-token-blocks", "Block Arasta of the Endless Web with Myr Battlesphere", "block: chump to survive (+137.60)", 1_000_000},
	// 3.4 million; 8.3 million before the cut.
	{"perf7962-haste-moves", "Cast Mystic Remora", "plan: Mystic Remora → Ichor Wellspring (+2.40)", 4_500_000},
}

func perfBoard(t *testing.T, name string) (*Policy, *state, aiseat.Input) {
	t.Helper()
	in := loadTestdataInput(t, "testdata/"+name+".json.gz")
	p := New()
	return p, p.newState(in), in
}

func TestCrowdedBoardsStayCheap(t *testing.T) {
	for _, tc := range perfBoards {
		t.Run(tc.name, func(t *testing.T) {
			_, _, in := perfBoard(t, tc.name)
			var d aiseat.Decision
			got := testing.AllocsPerRun(1, func() {
				d, _, _ = New().DecideTraced(t.Context(), in)
			})
			if label := in.Moves[d.Index].Label; label != tc.label || d.Reason != tc.reason {
				t.Errorf("decided %q (%s), want %q (%s)", label, d.Reason, tc.label, tc.reason)
			}
			if got > tc.allocs {
				t.Errorf("the decision allocates %.0f times, want at most %.0f", got, tc.allocs)
			}
		})
	}
}

// Each price decideBlock asks of a block window is the same with the window's
// reads kept as without them.
func TestBlockReadsPriceAsFreshScans(t *testing.T) {
	p, st, in := perfBoard(t, "perf7962-token-blocks")
	moves := in.Moves
	price := func(n int) float64 { return float64(n) }
	alt := func(*protocol.CardView) float64 { return 0 }
	clamp := func(_, pair []*protocol.CardView) float64 { return -float64(len(pair)) }
	type prices struct {
		loss, credit, needed, gang, pair float64
		partner                          *protocol.CardView
		single, on                       int
	}
	ask := func(i int) prices {
		atk, adding := st.blockOffer(moves, i)
		if atk == nil {
			return prices{}
		}
		var v prices
		gang := append(blockersOn(st, atk.InstanceID), adding...)
		v.on = len(gang)
		v.single = len(st.singleBlocks(moves, atk.InstanceID))
		v.loss, v.credit = p.blockerLoss(st, adding[0]), p.ownDeathCredit(st, adding[0])
		v.needed = p.neededElsewhere(st, moves, atk, adding, gang, price)
		v.gang = p.freeGangKill(st, moves, atk, gang, adding)
		v.pair, v.partner = p.pairBlockValue(st, moves, atk, blockersOn(st, atk.InstanceID), adding[0], price, alt, clamp)
		return v
	}
	var fresh []prices
	for i := 0; i < len(moves); i += 23 {
		fresh = append(fresh, ask(i))
	}
	st.readBlocks(moves)
	for k, want := range fresh {
		got := ask(k * 23)
		// The two values sum over a map, so the last bit may differ.
		near := func(a, b float64) bool { return a-b < 1e-9 && b-a < 1e-9 }
		if !near(got.loss, want.loss) || !near(got.credit, want.credit) || got.needed != want.needed ||
			!near(got.gang, want.gang) || !near(got.pair, want.pair) || got.partner != want.partner ||
			got.single != want.single || got.on != want.on {
			t.Errorf("move %d: %+v from the reads, %+v from the board", k*23, got, want)
		}
	}
	cp := *st
	if cp.reads() != nil {
		t.Errorf("a struct copy reads the original's blocks")
	}
	view := *st.view
	was := st.view
	st.view = &view
	if st.reads() != nil {
		t.Errorf("a state whose view was swapped reads the old blocks")
	}
	st.view = was
	if st.readsOf(slices.Clone(moves)) != nil {
		t.Errorf("another move list reads this one's blocks")
	}
}

// shortfall is the damage the two matchings of the other attackers' safe
// blocks differ by, with the creatures of the attacker left out never read.
func TestShortfallIsTheTwoMatchingsDifference(t *testing.T) {
	short := 0
	for seed := range uint64(400) {
		r := rand.New(rand.NewPCG(seed, 7962))
		s := &safeBlocks{pair: map[safePair]bool{}, with: map[string]int{}, short: map[string]int{}}
		for i := range 1 + r.IntN(7) {
			s.atks = append(s.atks, &protocol.CardView{InstanceID: fmt.Sprintf("a%d", i), Power: 1 + r.IntN(6)})
		}
		for i := range 1 + r.IntN(7) {
			s.free = append(s.free, &protocol.CardView{InstanceID: fmt.Sprintf("b%d", i)})
		}
		for _, a := range s.atks {
			for _, b := range s.free {
				s.pair[safePair{a.InstanceID, b.InstanceID}] = r.IntN(3) == 0
			}
		}
		can := func(a, b *protocol.CardView) bool { return s.pair[safePair{a.InstanceID, b.InstanceID}] }
		for range 2 { // the second round is remembered
			for _, atk := range s.atks {
				for i := range s.free {
					adding := s.free[i:min(i+1+i%2, len(s.free))]
					atks := withoutID(s.atks, atk.InstanceID)
					var free, without []*protocol.CardView
					for _, b := range s.free {
						if !slices.ContainsFunc(atks, func(a *protocol.CardView) bool { return can(a, b) }) {
							continue
						}
						free = append(free, b)
						if !containsCard(adding, b) {
							without = append(without, b)
						}
					}
					with, _ := matchBlocks(false, atks, free, can)
					wo, _ := matchBlocks(false, atks, without, can)
					want := max(wo-with, 0)
					if got := s.shortfall(atk.InstanceID, adding); got != want {
						t.Fatalf("seed %d, %s less %d from %d: shortfall %d, want %d", seed, atk.InstanceID, len(adding), i, got, want)
					}
					if want > 0 {
						short++
					}
				}
			}
		}
	}
	if short == 0 {
		t.Errorf("no board has a shortfall: the test proves nothing")
	}
}

// decideBlock takes its reads off again.
func TestDecideBlockDropsItsReads(t *testing.T) {
	p, st, in := perfBoard(t, "perf7962-token-blocks")
	_, _ = p.decideBlock(st, in.Moves)
	if st.blockReads != nil {
		t.Errorf("decideBlock left its reads on the state")
	}
}

// The search's kept damage and facts answer as the board does, and the block
// firstSaving picks is the one a scan in move order picked.
func TestBlockSetKeepsWhatConnects(t *testing.T) {
	_, st, in := perfBoard(t, "perf7962-token-blocks")
	var cands []blockCand
	for i := 0; i < len(in.Moves); i += 97 {
		if atk, adding := st.blockMove(in.Moves[i]); atk != nil && in.Moves[i].Kind == legal.KindBlock {
			cands = append(cands, blockCand{i: i, atk: atk, adding: adding, v: float64((i / 97) % 4)})
		}
	}
	saved := 0
	for _, life := range []int{1, 5, 20, 40, 80, 120, 200} {
		b := newBlockSet(st, in.Moves)
		b.life = life
		want, wantV := -1, 0.0
		for k, c := range cands {
			if b.after(c.atk, c.adding) == blockSurvives && (want < 0 || c.v > wantV) {
				want, wantV = k, c.v
			}
			for i := range b.atks {
				if b.thru[i] != b.throughNow(i) {
					t.Fatalf("life %d: attacker %d is kept at %d, the board says %d", life, i, b.thru[i], b.throughNow(i))
				}
			}
		}
		if want >= 0 {
			saved++
		}
		if got := b.firstSaving(cands); got != want {
			t.Errorf("life %d: firstSaving picks %d, the scan %d", life, got, want)
		}
	}
	if saved == 0 || saved == 7 {
		t.Errorf("%d of 7 lives have a saving block: the board proves nothing", saved)
	}
}

// couldBlock's kept answers are couldBlockNow's, and belong to one board.
func TestPairTableAnswersAsCouldBlockNow(t *testing.T) {
	for _, tc := range perfBoards {
		_, st, _ := perfBoard(t, tc.name)
		st.makePairTable()
		var creatures []*protocol.CardView
		for i := range st.view.Battlefield.Cards {
			if c := &st.view.Battlefield.Cards[i]; isCreature(c) {
				creatures = append(creatures, c)
			}
		}
		yes, no := 0, 0
		for range 2 { // the second round is answered from the table
			for _, seat := range st.view.Seats {
				for _, a := range creatures {
					for _, b := range creatures {
						got, want := couldBlock(st, seat.ID, a, b), couldBlockNow(st, seat.ID, a, b)
						if got != want {
							t.Fatalf("%s: %s blocks %s at %s: table %v, board %v", tc.name, b.Name, a.Name, seat.ID, got, want)
						}
						if want {
							yes++
						} else {
							no++
						}
					}
				}
			}
		}
		if yes == 0 || no == 0 {
			t.Fatalf("%s: %d pairs can block and %d cannot: the board proves nothing", tc.name, yes, no)
		}
		grown := *creatures[0]
		if st.pairs.cell(st.me, &grown, creatures[1]) != nil {
			t.Errorf("a copy of a card reads the card's answers")
		}
		st.noBlock = map[string]bool{creatures[0].InstanceID: true}
		if st.pairs.reads(st) {
			t.Errorf("the table is read while noBlock is set")
		}
		st.noBlock = nil
		view := *st.view
		st.view = &view
		if st.pairs.reads(st) {
			t.Errorf("the table is read for another view")
		}
	}
}

// The race's estimate from memory, and raceIfAny's early no, answer as a
// fresh raceNumbersNow does.
func TestRaceMemoAnswersAsAFreshEstimate(t *testing.T) {
	p, st, _ := perfBoard(t, "perf7962-haste-moves")
	_, fresh, _ := perfBoard(t, "perf7962-haste-moves")
	races, fails := 0, 0
	for k, def := range st.opps {
		if def.Eliminated {
			continue
		}
		swingOf := func(st *state) []*protocol.CardView {
			var out []*protocol.CardView
			for i := range st.view.Battlefield.Cards {
				if c := &st.view.Battlefield.Cards[i]; c.Controller == st.me && isCreature(c) && !c.Tapped {
					out = append(out, c)
				}
			}
			return out
		}
		swing, freshSwing := swingOf(st), swingOf(fresh)
		for _, life := range []int{3, 12, def.Life} {
			d := *def
			d.Life = life
			for n := 1; n <= len(swing); n++ {
				want := p.raceNumbersNow(fresh, &d, freshSwing[:n], defenderBlockers(fresh, fresh.opps[k].ID))
				bl := defenderBlockers(st, def.ID)
				e, ok := p.raceIfAny(st, &d, swing[:n], bl)
				if ok == want.raceFails(fresh, &d) {
					t.Errorf("%d at %s on %d: raceIfAny says %v, a fresh estimate %v", n, def.ID, life, ok, !ok)
				}
				if ok {
					races++
				} else {
					fails++
					e = p.raceNumbers(st, &d, swing[:n], bl)
				}
				if e.now != want.now || e.next != want.next || e.crack != want.crack || e.plain != want.plain {
					t.Errorf("%d at %s on %d: %d+%d crack %d, fresh %d+%d crack %d", n, def.ID, life, e.now, e.next, e.crack, want.now, want.next, want.crack)
				}
			}
		}
	}
	if races == 0 || fails == 0 {
		t.Errorf("%d swings race and %d do not: the board proves nothing", races, fails)
	}
	if _, n := st.crackMemory, len(st.crackMemory.races); n == 0 {
		t.Errorf("nothing was remembered")
	}
}

// crackBackKillers is crackBackThreat's count.
func TestCrackBackKillersIsTheThreatsCount(t *testing.T) {
	for _, tc := range perfBoards {
		p, st, _ := perfBoard(t, tc.name)
		home := homeBlockers(st)
		for n := 0; n <= len(home); n++ {
			for _, life := range []int{1, 10, 30, 60, 100} {
				ev := *st.myEval
				ev.Life = life
				st.myEval = &ev
				_, want := p.crackBackThreat(st, home[:n])
				if got := p.crackBackKillers(st, home[:n]); got != want {
					t.Errorf("%s, %d home on %d: %d killers, the threat has %d", tc.name, n, life, got, want)
				}
			}
		}
	}
}
