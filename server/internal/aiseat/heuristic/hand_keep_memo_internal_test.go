package heuristic

import (
	"context"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hand_keep_memo_internal_test.go pins #9948's memory of keep prices: it
// answers exactly as a fresh price, it prices again when anything in the
// state moves, a card that is not a hand row is never remembered, and a
// main phase with loot casts over a big hand decides exactly as it does
// with the memory off.

// keepMemoCard is a card for a hand of many kinds: lands of three
// colours, creatures at several costs, removal, a loot, a tutor and a
// cycler.
func keepMemoCard(r *rand.Rand, me string) protocol.CardView {
	c := protocol.CardView{InstanceID: uuid.NewString(), Owner: me, Controller: me}
	switch r.IntN(8) {
	case 0:
		c.Name, c.TypeLine = "Island", "Basic Land — Island"
		c.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "U"}}
	case 1:
		c.Name, c.TypeLine = "Swamp", "Basic Land — Swamp"
		c.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "B"}}
	case 2:
		c.Name, c.TypeLine = "Mountain", "Basic Land — Mountain"
		c.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "R"}}
	case 3:
		n := 1 + r.IntN(6)
		c.Name, c.TypeLine = fmt.Sprintf("Body %d", n), "Creature — Soldier"
		c.ManaCost, c.Power, c.Toughness = fmt.Sprintf("{%d}{B}", n), n, n
	case 4:
		c.Name, c.TypeLine, c.ManaCost = "Murder", "Instant", "{1}{B}{B}"
		c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	case 5:
		c.Name, c.TypeLine, c.ManaCost = "Faithless Looting", "Sorcery", "{R}"
		c.Purpose = &protocol.PurposeView{Draws: 2, Discards: 2}
	case 6:
		c.Name, c.TypeLine, c.ManaCost = "Frantic Search", "Instant", "{2}{U}"
		c.Purpose = &protocol.PurposeView{Draws: 2, Discards: 1}
	default:
		c.Name, c.TypeLine, c.ManaCost = "Think Twice", "Instant", "{1}{U}"
		c.Purpose = &protocol.PurposeView{Draws: 1}
	}
	return c
}

// keepMemoBoard is the bot's precombat main holding hand cards, with lands
// and a discard payoff on its battlefield, an opposing creature, and a
// cast move for each spell in hand, a land play for each land, and a pass.
func keepMemoBoard(t *testing.T, r *rand.Rand, hand int) (*Policy, aiseat.Input) {
	t.Helper()
	me := uuid.New()
	var bf []protocol.CardView
	for range 3 + r.IntN(6) {
		bf = append(bf, planLand([]string{"U", "B", "R"}[r.IntN(3)]))
	}
	if r.IntN(2) == 0 {
		bf = append(bf, protocol.CardView{Name: "Drake Haven", TypeLine: "Enchantment", Purpose: &protocol.PurposeView{
			DiscardPayoff: &protocol.DiscardPayoffView{Any: true, Tokens: 1},
		}})
	}
	v := planSeatView(me, bf)
	v.Seats[0].MaxHandSize = 7
	opp := uuid.NewString()
	v.Seats = append(v.Seats, protocol.PlayerView{ID: opp, Seat: 1, Life: 40, MaxHandSize: 7})
	v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{
		InstanceID: uuid.NewString(), Name: "Ogre", TypeLine: "Creature — Ogre", Power: 3, Toughness: 3, Owner: opp, Controller: opp,
	})
	moves := []legal.Move{{Type: legal.TypePassPriority, Player: me, Kind: legal.KindPass, Label: "Pass priority"}}
	for range hand {
		c := keepMemoCard(r, me.String())
		v.Seats[0].Hand.Cards = append(v.Seats[0].Hand.Cards, c)
		params := mustJSONInternal(t, map[string]any{"instance_id": c.InstanceID})
		if isLand(&c) {
			moves = append(moves, legal.Move{Type: legal.TypeCastSpell, Player: me, Kind: legal.KindLand, Label: "Play " + c.Name, Params: params})
			continue
		}
		moves = append(moves, legal.Move{Type: legal.TypeCastSpell, Player: me, Kind: legal.KindCast, Label: "Cast " + c.Name, Params: params})
	}
	return New(), aiseat.Input{Seat: me, View: v, Moves: moves}
}

// withMemoCheck runs f with every remembered keep price checked against a
// fresh one.
func withMemoCheck(t *testing.T, f func()) {
	t.Helper()
	handKeepMemoCheck = true
	defer func() { handKeepMemoCheck = false }()
	f()
}

func TestHandKeepMemoAnswersAsAFreshPrice(t *testing.T) {
	r := rand.New(rand.NewPCG(9948, 1))
	for board := range 30 {
		p, in := keepMemoBoard(t, r, 8+r.IntN(16))
		st := p.newState(in)
		hand := st.seat.Hand.Cards
		for i := range hand {
			if got, want := st.handKeepValue(p.cfg, &hand[i]), st.handKeepValueNow(p.cfg, &hand[i]); got != want {
				t.Fatalf("board %d, %s: remembered %v, fresh %v", board, hand[i].Name, got, want)
			}
		}
		memo := st.handKeeps.recent[0]
		if slices.Contains(memo.have, false) {
			t.Fatalf("board %d: %d cards in hand, not each remembered: %+v", board, len(hand), memo)
		}
		withMemoCheck(t, func() {
			for range 3 * len(hand) {
				i := r.IntN(len(hand))
				_ = st.handKeepValue(p.cfg, &hand[i])
			}
		})
		if st.handKeeps.recent[0] != memo {
			t.Fatalf("board %d: asking again priced the hand again", board)
		}

		// A flag set for one question and cleared after finds the
		// prices it left.
		st.drawAtEndStep = !st.drawAtEndStep
		_ = st.handKeepValue(p.cfg, &hand[0])
		st.drawAtEndStep = !st.drawAtEndStep
		_ = st.handKeepValue(p.cfg, &hand[0])
		if st.handKeeps.recent[0] != memo {
			t.Fatalf("board %d: a flag set and cleared lost the prices made before it", board)
		}

		// Anything the state holds moves: the memory is dropped, and the
		// answers are a fresh price's again.
		out := hand[r.IntN(len(hand))].InstanceID
		cfg := p.cfg
		for _, change := range []func(){
			func() { st.myMana += 3 },
			func() { st.drawAtEndStep = !st.drawAtEndStep },
			func() { st.cleanupKept = out },
			func() { st.heldUp = map[string]float64{out: 1} },
			func() { st.heldUp[uuid.NewString()] = 2 },
			func() { st.myEval.Life -= 10 },
			// Edited in place, behind the state's pointers.
			func() { st.view.Battlefield.Cards[0].Tapped = !st.view.Battlefield.Cards[0].Tapped },
			func() { st.view.Battlefield.Cards[len(st.view.Battlefield.Cards)-1].Toughness++ },
			func() { st.opps[0].Life -= 7 },
			func() { cfg.DiscardByDistance = !cfg.DiscardByDistance },
			func() {
				seat := *st.seat
				seat.Hand.Cards = slices.DeleteFunc(slices.Clone(seat.Hand.Cards), func(c protocol.CardView) bool { return c.InstanceID == out })
				st.seat = &seat
			},
		} {
			before := st.handKeeps.recent[0]
			change()
			h := st.seatHand()
			for i := range h {
				if got, want := st.handKeepValue(cfg, &h[i]), st.handKeepValueNow(cfg, &h[i]); got != want {
					t.Fatalf("board %d, %s after a change: remembered %v, fresh %v", board, h[i].Name, got, want)
				}
			}
			if len(h) > 0 && st.handKeeps.recent[0] == before {
				t.Fatalf("board %d: the memory outlived a change", board)
			}
		}

		// A card that is not a hand row is never remembered, even with a
		// hand card's instance ID.
		c := st.seatHand()[0]
		c.ManaCost = "{9}{B}{B}"
		_ = st.handKeepValue(cfg, &c)
		if got, want := st.handKeepValue(cfg, &c), st.handKeepValueNow(cfg, &c); got != want {
			t.Fatalf("board %d: a copy of %s answered %v, fresh %v", board, c.Name, got, want)
		}
	}
}

func TestHandKeepMemoLeavesDecisionsUnchanged(t *testing.T) {
	r := rand.New(rand.NewPCG(9948, 2))
	for board := range 30 {
		p, in := keepMemoBoard(t, r, 10+r.IntN(14))
		handKeepMemoOff = true
		off, errOff := p.Decide(context.Background(), in)
		handKeepMemoOff = false
		var on aiseat.Decision
		var errOn error
		withMemoCheck(t, func() { on, errOn = p.Decide(context.Background(), in) })
		if (errOff == nil) != (errOn == nil) || on.Index != off.Index || on.Reason != off.Reason {
			t.Fatalf("board %d: memory on picked %d (%q, %v), off %d (%q, %v)", board, on.Index, on.Reason, errOn, off.Index, off.Reason, errOff)
		}
	}
}

// TestHandKeepMemoSkipsOnlyMemories pins the fields the memory leaves out
// of its key: each is a field of the state, and a pointer to a memory of
// its own, so setting it changes no keep price.
func TestHandKeepMemoSkipsOnlyMemories(t *testing.T) {
	st := reflect.TypeFor[state]()
	for name := range handKeepMemoSkip {
		f, ok := st.FieldByName(name)
		if !ok {
			t.Errorf("handKeepMemoSkip names %q, which is not a state field", name)
			continue
		}
		if f.Type.Kind() != reflect.Pointer {
			t.Errorf("handKeepMemoSkip names %q, a %s: only a pointer to a memory may be left out of the key", name, f.Type)
		}
	}
}
