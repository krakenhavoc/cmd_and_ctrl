package heuristic

import (
	"encoding/json"
	"math/rand"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// manyCounterPrompts is the exemplar window with tokens of many sizes on
// both sides and the prompt asked `prompts` times over, each with an answer
// for every creature (#9703's board, smaller).
func manyCounterPrompts(t *testing.T, r *rand.Rand, tokens, prompts int) aiseat.Input {
	t.Helper()
	in, ex := exemplarWindow(t)
	first := in.View.PendingChoices[0]
	picks := *first.PickTarget
	picks.Cards = append([]string(nil), picks.Cards...)
	opp := ""
	for _, s := range in.View.Seats {
		if s.ID != ex.Controller {
			opp = s.ID
		}
	}
	keywords := []string{"Flying", "Lifelink", "Trample", "Vigilance"}
	for i := range tokens {
		c := protocol.CardView{
			InstanceID: uuid.NewString(), Name: "Saproling", TypeLine: "Token Creature — Saproling", IsToken: true,
			Controller: ex.Controller, Owner: ex.Controller, Power: r.Intn(5), Toughness: 1 + r.Intn(5),
			Tapped: r.Intn(3) == 0, SummoningSick: r.Intn(3) == 0,
		}
		if r.Intn(2) == 0 {
			c.Abilities = []string{keywords[r.Intn(len(keywords))]}
		}
		if i%5 == 4 {
			c.Controller, c.Owner = opp, opp
		}
		in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, c)
		picks.Cards = append(picks.Cards, c.InstanceID)
	}
	in.View.PendingChoices, in.Moves = nil, nil
	for range prompts {
		ch := first
		pt := picks
		// Each prompt offers its own part of the board, in its own order.
		pt.Cards = append([]string(nil), picks.Cards...)
		r.Shuffle(len(pt.Cards), func(i, j int) { pt.Cards[i], pt.Cards[j] = pt.Cards[j], pt.Cards[i] })
		pt.Cards = pt.Cards[:len(pt.Cards)-r.Intn(3)]
		ch.ID, ch.PickTarget = uuid.NewString(), &pt
		in.View.PendingChoices = append(in.View.PendingChoices, ch)
		for _, id := range pt.Cards {
			params, err := json.Marshal(map[string]any{"choice_id": ch.ID, "target": map[string]string{"kind": "card", "id": id}})
			if err != nil {
				t.Fatal(err)
			}
			in.Moves = append(in.Moves, legal.Move{Type: "resolve_choice", Player: in.Seat, Kind: legal.KindChoice, Params: params})
		}
	}
	return in
}

// TestKeptCounterHostsPriceEveryAnswerAlike: every answer is worth exactly
// what it is worth with nothing kept.
func TestKeptCounterHostsPriceEveryAnswerAlike(t *testing.T) {
	r := rand.New(rand.NewSource(9703))
	for range 20 {
		in := manyCounterPrompts(t, r, 5+r.Intn(20), 1+r.Intn(4))
		p := New()
		plain, kept := p.newState(in), p.newState(in)
		drop := kept.keepCounterHosts()
		for i, m := range in.Moves {
			want, wantWhy := p.valueOfChoice(plain, m)
			got, gotWhy := p.valueOfChoice(kept, m)
			if got != want || gotWhy != wantWhy {
				t.Fatalf("answer %d: %v (%s) kept, %v (%s) read afresh", i, got, gotWhy, want, wantWhy)
			}
		}
		drop()
	}
}

// TestCounterHostsAreReadOnceAPrompt: the answers of a prompt share one
// read, a copy of the state doesn't use it, and nothing outlasts the
// decision.
func TestCounterHostsAreReadOnceAPrompt(t *testing.T) {
	in := manyCounterPrompts(t, rand.New(rand.NewSource(1)), 20, 3)
	p := New()
	st := p.newState(in)
	drop := st.keepCounterHosts()
	for _, m := range in.Moves {
		p.valueOfChoice(st, m)
	}
	if n := len(st.counterHosts.prompts); n != 3 {
		t.Fatalf("%d prompts read, want 3", n)
	}
	ch := &st.view.PendingChoices[0]
	for key := range st.counterHosts.prompts {
		ch = key
		break
	}
	first := p.counterHostGains(st, ch, 1)
	if p.counterHostGains(st, ch, 1) != first {
		t.Error("the prompt was read again")
	}
	other := *st
	if p.counterHostGains(&other, ch, 1) == first {
		t.Error("a copy of the state used the reads of the one it was copied from")
	}
	drop()
	if st.counterHosts != nil {
		t.Error("the reads outlast the decision")
	}
}
