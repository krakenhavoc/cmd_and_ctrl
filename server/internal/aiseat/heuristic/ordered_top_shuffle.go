package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ordered_top_shuffle.go is #7410's Config.KeepOrderedTop: the "may
// shuffle" that follows an order the bot has just set on a library's top
// (Ponder, Omen and Pondering Mage on its own, Portent and Natural
// Selection on any player's).
//
// The confirm priced like any other offer, so the bot always took it. In
// judged38's seed 1381609 it ordered heuristic1's top three with Portent
// and then had that player shuffle the order away. The prompt now says
// what its yes does (PendingChoiceView.AcceptShufflesOrderedTop), and the
// answer compares the card the bot left on top with a random card of the
// same library: its own top is kept when it is worth at least as much, an
// opponent's when it is worth no more to them.
//
// The confirm names no card, and the view does not show the bot an
// opponent's library, so the card is remembered from the order prompt,
// where the bot was shown it. A random card is priced by libraryMean, from
// cards already seen out of that library. Nothing here reads a card the
// seat was not shown. A policy that did not answer the order prompt itself
// (one built mid-chain) has no memory of it and takes the offer as before.

// orderedTopMemo is the card the policy left on top of a library it put
// in order, and the prompt it did it for.
type orderedTopMemo struct {
	seat   string
	turn   int
	source string
	top    protocol.CardView
}

// noteOrderedTop remembers the card on top when the decision answers an
// ordering prompt of the bot's own. A later one replaces it.
func (p *Policy) noteOrderedTop(st *state, moves []legal.Move, d aiseat.Decision) {
	if !p.cfg.KeepOrderedTop || d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindChoice {
		return
	}
	cp := decode[choiceParams](moves[d.Index].Params)
	ch := st.choices[cp.ChoiceID]
	if ch == nil || ch.Chooser != st.me || (ch.Kind != choicePutInLibrary && ch.Kind != "look_at_top") {
		return
	}
	p.orderedTop = nil
	if len(cp.TopOrder) == 0 {
		return
	}
	for i := range ch.Options {
		if c := &ch.Options[i]; c.InstanceID == cp.TopOrder[0] && c.Name != "" {
			p.orderedTop = &orderedTopMemo{seat: st.me, turn: st.turn, source: ch.Source, top: *c}
			return
		}
	}
}

// orderedTopAnswer answers a confirm whose yes shuffles away the order the
// bot just set. ok is false for every other prompt, and when the policy
// does not know what it left on top.
func (p *Policy) orderedTopAnswer(st *state, ch *protocol.PendingChoiceView, yes bool) (float64, string, bool) {
	if !p.cfg.KeepOrderedTop || ch == nil || !ch.AcceptShufflesOrderedTop || ch.Chooser != st.me {
		return 0, "", false
	}
	h := p.orderedTop
	if h == nil || h.seat != st.me || h.turn != st.turn || h.source != ch.Source {
		return 0, "", false
	}
	owner := h.top.Owner
	if owner == "" {
		owner = st.me
	}
	top, random := st.topWorth(p.cfg, owner, &h.top), p.libraryMean(st, owner)
	keep := top >= random
	if owner != st.me {
		keep = top <= random
	}
	why := "may shuffle: a random top is better than the order set"
	if keep {
		why = "may shuffle: keep the order just set"
	}
	if yes == keep {
		return 0.25, why, true
	}
	return 1, why, true
}

// topWorth is what c on top of owner's library is worth to owner as the
// next draw.
func (st *state) topWorth(cfg Config, owner string, c *protocol.CardView) float64 {
	if owner == st.me {
		return st.drawValue(cfg, c)
	}
	return st.opponentTopCost(cfg, c)
}

// libraryMean is what a random card of owner's library is worth to owner,
// priced as topWorth prices the card left on top: the mean of the cards
// seen out of that library, shrunk toward ScryKeep by drawPrior. It is
// Policy.drawValue's estimate (dredge.go), for any seat's library.
func (p *Policy) libraryMean(st *state, owner string) float64 {
	sum, n := float64(drawPrior)*p.cfg.ScryKeep, float64(drawPrior)
	add := func(cards []protocol.CardView) {
		for i := range cards {
			c := &cards[i]
			if c.Owner != owner || c.IsCommander || c.IsToken || c.Name == "" || (c.FaceDown && !c.KnownByYou) {
				continue
			}
			fresh := *c
			fresh.Tapped, fresh.SummoningSick, fresh.Restrictions = false, false, nil
			sum += st.topWorth(p.cfg, owner, &fresh)
			n++
		}
	}
	// The view's slices, so the sum is taken in the same order every run.
	for i := range st.view.Seats {
		if st.view.Seats[i].ID == owner {
			add(st.view.Seats[i].Hand.Cards)
			add(st.view.Seats[i].Graveyard.Cards)
		}
	}
	add(st.view.Battlefield.Cards)
	add(st.view.Exile.Cards)
	return sum / n
}
