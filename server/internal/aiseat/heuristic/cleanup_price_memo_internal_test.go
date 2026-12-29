package heuristic

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cleanup_price_memo_internal_test.go pins #9914's memory of the cleanup
// discard's prices: every ask answers as a fresh read, a state changed in
// place is priced again, and a big end-step hand is priced once a card,
// not once a card for every cast.

// bigEndStep is the bot's own end step with a hand of n cards, many over
// its maximum: removal instants, creature spells and lands, mixed by r,
// and an opponent with creatures to aim the removal at. It returns the
// input with a cast of each removal at each creature, and a pass.
func bigEndStep(t *testing.T, r *rand.Rand, n int) aiseat.Input {
	t.Helper()
	me, opp := uuid.New(), uuid.NewString()
	var bf []protocol.CardView
	for range 6 {
		bf = append(bf, planLand("{W}"), planLand("{B}"))
	}
	v := planSeatView(me, bf)
	v.Turn.Step = "end"
	v.Turn.Seq = 12
	v.Seats[0].MaxHandSize = 7
	v.Seats = append(v.Seats, protocol.PlayerView{ID: opp, Life: 40, MaxHandSize: 7})
	var targets []string
	for i := range 5 {
		c := protocol.CardView{
			InstanceID: uuid.NewString(), Name: fmt.Sprintf("Ogre %d", i), TypeLine: "Creature — Ogre",
			Power: 1 + r.IntN(5), Toughness: 1 + r.IntN(5), Controller: opp, Owner: opp,
		}
		v.Battlefield.Cards = append(v.Battlefield.Cards, c)
		targets = append(targets, c.InstanceID)
	}
	in := aiseat.Input{Seat: me, View: v}
	in.Moves = append(in.Moves, legal.Move{Type: legal.TypePassPriority, Player: me, Kind: legal.KindPass, Label: "Pass priority"})
	for i := range n {
		id := uuid.NewString()
		var c protocol.CardView
		switch r.IntN(3) {
		case 0:
			c = protocol.CardView{Name: "Mortify", TypeLine: "Instant", ManaCost: "{1}{W}{B}",
				Colors: []string{"W", "B"}, Purpose: &protocol.PurposeView{Answers: &[]string{"remove"}}}
		case 1:
			mv := 2 + r.IntN(6)
			c = protocol.CardView{Name: fmt.Sprintf("Dragon %d", i), TypeLine: "Creature — Dragon",
				ManaCost: fmt.Sprintf("{%d}{B}", mv-1), Power: mv, Toughness: mv, Colors: []string{"B"}}
		default:
			c = planLand("{W}")
			c.TypeLine = "Basic Land — Plains"
		}
		c.InstanceID, c.Owner, c.Controller, c.KnownByYou = id, me.String(), me.String(), true
		v.Seats[0].Hand.Cards = append(v.Seats[0].Hand.Cards, c)
		if c.TypeLine != "Instant" {
			continue
		}
		for _, tg := range targets {
			params, err := json.Marshal(map[string]any{
				"instance_id": id, "from_zone": "hand",
				"targets": []map[string]string{{"kind": "card", "id": tg}},
			})
			if err != nil {
				t.Fatal(err)
			}
			in.Moves = append(in.Moves, legal.Move{
				Type: legal.TypeCastSpell, Player: me, Kind: legal.KindCast,
				Label: "Mortify " + tg, Source: uuid.MustParse(id), Params: params,
			})
		}
	}
	in.View = v
	return in
}

// withCleanupPriceOnce is DefaultConfig's policy with the switch set.
func withCleanupPriceOnce(on bool) *Policy {
	c := DefaultConfig()
	c.CleanupPriceOnce = on
	return NewWithConfig(c)
}

func TestTheCleanupPriceMemoAnswersAsAFreshRead(t *testing.T) {
	r := rand.New(rand.NewPCG(9914, 1))
	for deal := range 15 {
		in := bigEndStep(t, r, 8+r.IntN(16))
		on, off := withCleanupPriceOnce(true), withCleanupPriceOnce(false)
		st, fresh := on.newState(in), off.newState(in)
		for _, m := range in.Moves {
			if got, want := on.cleanupDiscards(st, m), off.cleanupDiscards(fresh, m); got != want {
				t.Fatalf("deal %d, %s: remembered %v, a fresh read %v", deal, m.Label, got, want)
			}
		}
		for _, c := range in.View.Seats[0].Hand.Cards {
			if got, want := on.cleanupPriceOnce(st, c.InstanceID), off.cleanupPrice(fresh, c.InstanceID); got != want {
				t.Fatalf("deal %d, %s: remembered %v, a fresh read %v", deal, c.Name, got, want)
			}
		}
	}
}

// A hand changed in place (withHandOut, as the kept-hand order does) is
// priced again, and the whole hand once it is put back.
func TestTheCleanupPriceMemoIsAskedAgainWhenTheHandMoves(t *testing.T) {
	r := rand.New(rand.NewPCG(9914, 2))
	for deal := range 20 {
		in := bigEndStep(t, r, 12+r.IntN(10))
		p := withCleanupPriceOnce(true)
		st := p.newState(in)
		hand := in.View.Seats[0].Hand.Cards
		for _, c := range hand {
			p.cleanupPriceOnce(st, c.InstanceID)
		}
		out := map[string]bool{}
		for _, c := range hand {
			if r.IntN(2) == 0 {
				out[c.InstanceID] = true
			}
		}
		st.withHandOut(out, func() {
			for _, c := range hand {
				if out[c.InstanceID] {
					continue
				}
				if got, want := p.cleanupPriceOnce(st, c.InstanceID), p.cleanupPrice(st, c.InstanceID); got != want {
					t.Fatalf("deal %d, %s with %d cards out: remembered %v, a fresh read %v", deal, c.Name, len(out), got, want)
				}
			}
		})
		was := st.myMana
		st.myMana += 3
		for _, c := range hand {
			if got, want := p.cleanupPriceOnce(st, c.InstanceID), p.cleanupPrice(st, c.InstanceID); got != want {
				t.Fatalf("deal %d, %s with mana lent: remembered %v, a fresh read %v", deal, c.Name, got, want)
			}
		}
		st.myMana = was
		for _, c := range hand {
			if got, want := p.cleanupPriceOnce(st, c.InstanceID), p.cleanupPrice(st, c.InstanceID); got != want {
				t.Fatalf("deal %d, %s with the hand back: remembered %v, a fresh read %v", deal, c.Name, got, want)
			}
		}
	}
}

// The end step of #9914's seed 5006, made up: every cast asks whether the
// cleanup discards its card, and the hand is priced once a card for all of
// them.
func TestABigEndStepHandIsPricedOnceACard(t *testing.T) {
	in := bigEndStep(t, rand.New(rand.NewPCG(9914, 3)), 22)
	casts := len(in.Moves) - 1
	if casts < 20 {
		t.Fatalf("the deal offers %d casts; the test wants many", casts)
	}
	p := withCleanupPriceOnce(true)
	st := p.newState(in)
	var memo *cleanupPriceMemo
	for _, m := range in.Moves {
		p.cleanupDiscards(st, m)
		if memo == nil {
			memo = st.cleanupPrices
		}
	}
	if memo == nil || st.cleanupPrices != memo {
		t.Fatalf("the memory was made afresh between asks on one unchanged state")
	}
	if got, want := len(memo.prices), len(in.View.Seats[0].Hand.Cards); got != want {
		t.Errorf("%d cards priced, want the hand's %d", got, want)
	}
}

// The whole decision picks as before, with every remembered price checked
// against a fresh one.
func TestABigEndStepDecidesAsBeforeWithTheMemo(t *testing.T) {
	cleanupPriceMemoCheck = true
	defer func() { cleanupPriceMemoCheck = false }()
	r := rand.New(rand.NewPCG(9914, 4))
	for deal := range 4 {
		in := bigEndStep(t, r, 10+r.IntN(14))
		on, err := withCleanupPriceOnce(true).Decide(t.Context(), in)
		if err != nil {
			t.Fatal(err)
		}
		off, err := withCleanupPriceOnce(false).Decide(t.Context(), in)
		if err != nil {
			t.Fatal(err)
		}
		if on.Index != off.Index || on.Reason != off.Reason {
			t.Errorf("deal %d: with the memo %q (%s), without %q (%s)", deal,
				in.Moves[on.Index].Label, on.Reason, in.Moves[off.Index].Label, off.Reason)
		}
	}
}

func BenchmarkBigEndStepDecision(b *testing.B) {
	t := &testing.T{}
	in := bigEndStep(t, rand.New(rand.NewPCG(9914, 3)), 22)
	for _, on := range []bool{false, true} {
		b.Run(fmt.Sprintf("CleanupPriceOnce=%v", on), func(b *testing.B) {
			p := withCleanupPriceOnce(on)
			for b.Loop() {
				if _, err := p.Decide(b.Context(), in); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
