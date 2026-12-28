package heuristic

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cleanup_price_memo_internal_test.go pins #9914's memory of cleanup
// prices: it answers exactly as a fresh price, it prices again when what
// a price reads moves or the state is a copy, and one end step's worth of
// cast moves over a big hand prices each card once.

// bigHandCard is a card for a hand of many kinds: lands of two colours,
// creatures at several costs, removal and draw instants.
func bigHandCard(r *rand.Rand, me string) protocol.CardView {
	c := protocol.CardView{InstanceID: uuid.NewString(), Owner: me, Controller: me}
	switch r.IntN(6) {
	case 0:
		c.Name, c.TypeLine = "Island", "Basic Land — Island"
		c.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "U"}}
	case 1:
		c.Name, c.TypeLine = "Plains", "Basic Land — Plains"
		c.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "W"}}
	case 2:
		n := 1 + r.IntN(6)
		c.Name, c.TypeLine = fmt.Sprintf("Body %d", n), "Creature — Soldier"
		c.ManaCost, c.Power, c.Toughness = fmt.Sprintf("{%d}{W}", n), n, n
	case 3:
		c.Name, c.TypeLine, c.ManaCost = "Murder", "Instant", "{1}{B}{B}"
		c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	case 4:
		c.Name, c.TypeLine, c.ManaCost = "Think Twice", "Instant", "{1}{U}"
		c.Purpose = &protocol.PurposeView{Draws: 1}
	default:
		c.Name, c.TypeLine, c.ManaCost = "Generous Gift", "Instant", "{2}{W}"
		c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	}
	return c
}

// bigHandEndStep is the bot's own end step holding hand cards, with lands
// and an opposing creature on the battlefield, and a cast move for each
// nonland card in hand.
func bigHandEndStep(t *testing.T, r *rand.Rand, hand int) (*Policy, *state, []legal.Move) {
	t.Helper()
	me := uuid.New()
	var bf []protocol.CardView
	for range 4 + r.IntN(5) {
		bf = append(bf, planLand([]string{"W", "U", "B"}[r.IntN(3)]))
	}
	v := planSeatView(me, bf)
	v.Turn.Step = "end"
	v.Seats[0].MaxHandSize = 7
	opp := uuid.NewString()
	v.Seats = append(v.Seats, protocol.PlayerView{ID: opp, Seat: 1, Life: 40, MaxHandSize: 7})
	v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{
		InstanceID: uuid.NewString(), Name: "Ogre", TypeLine: "Creature — Ogre", Power: 3, Toughness: 3, Owner: opp, Controller: opp,
	})
	var moves []legal.Move
	for range hand {
		c := bigHandCard(r, me.String())
		v.Seats[0].Hand.Cards = append(v.Seats[0].Hand.Cards, c)
		if c.ManaCost != "" {
			moves = append(moves, legal.Move{Type: legal.TypeCastSpell, Player: me, Kind: legal.KindCast,
				Label: "Cast " + c.Name, Params: mustJSONInternal(t, map[string]any{"instance_id": c.InstanceID})})
		}
	}
	p := New()
	st := p.newState(aiseat.Input{Seat: me, View: v, Moves: moves})
	return p, st, moves
}

// cleanupDiscardsFresh is cleanupDiscardsWithout with every price fresh.
func cleanupDiscardsFresh(p *Policy, st *state, m legal.Move) bool {
	over := len(st.seat.Hand.Cards) - st.seat.MaxHandSize
	id := decode[castParams](m.Params).InstanceID
	at := -1
	for i := range st.seat.Hand.Cards {
		if st.seat.Hand.Cards[i].InstanceID == id {
			at = i
		}
	}
	if over <= 0 || at < 0 {
		return false
	}
	keep := p.cleanupPriceNow(st, id)
	below := 0
	for i := range st.seat.Hand.Cards {
		if i == at {
			continue
		}
		if k := p.cleanupPriceNow(st, st.seat.Hand.Cards[i].InstanceID); k < keep || (k == keep && i < at) {
			below++
		}
	}
	return below < over
}

func TestCleanupPriceRemembersAsAFreshPrice(t *testing.T) {
	r := rand.New(rand.NewPCG(9914, 1))
	for board := range 40 {
		p, st, moves := bigHandEndStep(t, r, 8+r.IntN(20))
		for _, m := range moves {
			if got, want := p.cleanupDiscards(st, m), cleanupDiscardsFresh(p, st, m); got != want {
				t.Fatalf("board %d, %s: remembered %v, fresh %v", board, m.Label, got, want)
			}
		}
		memo := st.cleanupPrices
		if memo == nil || len(memo.prices) != len(st.seat.Hand.Cards) {
			t.Fatalf("board %d: %d cards in hand, %v remembered; want each card priced once", board, len(st.seat.Hand.Cards), memo)
		}
		for range len(moves) {
			_ = p.cleanupDiscards(st, moves[r.IntN(len(moves))])
		}
		if st.cleanupPrices != memo || len(memo.prices) != len(st.seat.Hand.Cards) {
			t.Fatalf("board %d: asking again priced the hand again", board)
		}

		// What a price reads moves: the memory is dropped, and the
		// answers are a fresh price's again.
		hand := st.seat.Hand.Cards
		kept := hand[r.IntN(len(hand))].InstanceID
		for _, change := range []func(){
			func() { st.cleanupKept = kept },
			func() { st.drawAtEndStep = true },
			func() { st.myMana += 3 },
			func() { st.heldUp = map[string]float64{kept: 1} },
		} {
			change()
			for _, c := range hand {
				if got, want := p.cleanupPrice(st, c.InstanceID), p.cleanupPriceNow(st, c.InstanceID); got != want {
					t.Fatalf("board %d, %s after a change: remembered %v, fresh %v", board, c.Name, got, want)
				}
			}
		}
		if st.cleanupPrices == memo {
			t.Fatalf("board %d: the memory outlived the changes", board)
		}

		// A copy of the state keeps its own memory.
		next := *st
		_ = p.cleanupPrice(&next, kept)
		if next.cleanupPrices == st.cleanupPrices {
			t.Fatalf("board %d: a copied state shares its original's memory", board)
		}
	}
}
