package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_engine.go is #7401's Config.SacrificeKeepsEngines (#3615
// judged37): a sacrifice or keep pick among the bot's own permanents
// gave up the engine for a token.
//
//   - A keep pick read backwards. Promise of Loyalty asks "choose a
//     creature you control to keep; you sacrifice the rest" as a
//     one-of-N own_permanents pick, and ownPermanentsValue prices what
//     an own_permanents pick names as given up. The bot named its 1/1
//     Bird token to keep (−2.66) over Emeria Angel (−5.80) and
//     sacrificed the Angel (judged-38b22dfb-1723-s1, seed 975507, T5).
//     A prompt whose question carries keepPickMarker is now priced by
//     what it sacrifices: the candidates it does not name.
//   - What an engine makes was not in its sacrifice price. The Eldest
//     Reborn's chapter I priced Stridehangar Automaton at its 1/4 body
//     (−3.3) and the Thopter token it pumps at its pumped 2/2 flier
//     (−4.4), and the Automaton went (judged-cda17709-1743-s2, seed
//     975605, T6). With the switch on, sacrificing one of the bot's own
//     permanents also costs engineLoss: what its declared anthems give
//     the creatures that stay (lord_anthem.go's term, for its own), what
//     its landfall rows pay over the lands the bot expects
//     (landfall.go), and its declared yield (engine_yield.go).
//
// Off (the baseline and the arena's `heuristic-sacengineflat`), a keep
// pick is priced as a give-up and a sacrifice by sacrificeLoss alone.

// KeepPickMarker is what every "choose … to keep" own_permanents
// question carries before what happens to the rest: Promise of Loyalty's
// "to keep; you sacrifice the rest", Cataclysm's and Cataclysmic
// Gearhulk's "to keep; the rest are sacrificed". Exported for the test
// that pins the cards' wording.
const KeepPickMarker = " to keep; "

// isKeepPick reports whether own_permanents prompt ch names what its
// chooser keeps rather than what it gives up.
func isKeepPick(ch *protocol.PendingChoiceView) bool {
	return ch != nil && ch.Kind == choiceOwnPermanents && strings.Contains(ch.Reason, KeepPickMarker)
}

// keepPickValue scores one answer to a keep pick: minus what sacrificing
// every candidate it does not name costs. The second return is false
// when the switch is off or the prompt is not a keep pick.
func (p *Policy) keepPickValue(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.SacrificeKeepsEngines || !isKeepPick(ch) {
		return 0, false
	}
	kept := make(map[string]bool, len(named))
	for _, id := range named {
		kept[id] = true
	}
	gone := map[string]bool{}
	var ids []string
	for i := range ch.Options {
		if id := ch.Options[i].InstanceID; !kept[id] {
			gone[id] = true
			ids = append(ids, id)
		}
	}
	// In the prompt's order, so the sum is the same on every replay.
	var v float64
	for i := range ch.Options {
		o := &ch.Options[i]
		if !gone[o.InstanceID] {
			continue
		}
		c := st.bf[o.InstanceID]
		if c == nil {
			c = o
		}
		v -= st.sacrificeLoss(p.cfg, c) + p.engineLoss(st, c, gone)
	}
	v += p.sacrificePickPayoffs(st, ids)
	return v, true
}

// engineLoss is what sacrificing the bot's own permanent c costs beyond
// its body: what its anthems give the creatures that stay (those not in
// `gone`), what its landfall rows pay, and its declared yield. Zero with
// the switch off and for a permanent the bot does not control.
func (p *Policy) engineLoss(st *state, c *protocol.CardView, gone map[string]bool) float64 {
	if !p.cfg.SacrificeKeepsEngines || c == nil || c.Controller != st.me {
		return 0
	}
	v := st.ownAnthemLoss(c, gone) + p.keywordGrantLoss(st, c, gone)
	v += p.landfallLoss(st, c)
	v += p.engineYieldValue(st, c)
	return max(v, 0)
}

// ownAnthemLoss is what the creatures c's anthems reach lose when the
// bot's own c leaves: the bot's creatures that stay shrink (a loss), an
// opponent's grow back (a gain). A creature in `gone` leaves too and is
// not counted.
func (st *state) ownAnthemLoss(c *protocol.CardView, gone map[string]bool) float64 {
	var v float64
	for _, a := range c.Anthems {
		for _, id := range a.Creatures {
			x := st.bf[id]
			if id == c.InstanceID || gone[id] || x == nil || !isCreature(x) {
				continue
			}
			loss := st.w.CreatureValue(x)
			shrunk := *x
			shrunk.Power -= a.Power
			shrunk.Toughness -= a.Toughness
			if shrunk.Toughness-x.DamageMarked > 0 {
				loss -= st.w.CreatureValue(&shrunk)
			}
			if x.Controller != st.me {
				loss = -loss
			}
			v += loss
		}
	}
	return v
}

// landfallLoss is what the bot's landfall pays per land with c on the
// battlefield less without it, times the lands it expects: Emeria
// Angel's Bird on each land. Zero when the Config does not price
// landfall payoffs.
func (p *Policy) landfallLoss(st *state, c *protocol.CardView) float64 {
	cfg := p.cfg
	if !cfg.PriceLandfallPayoffs || st.view == nil || st.seat == nil {
		return 0
	}
	own := st.landfallRows(cfg, c)
	extra := 0
	if cfg.PriceLandfallDoublers {
		extra = landfallExtraTriggers(c)
	}
	if own == 0 && extra == 0 {
		return 0
	}
	board, k := st.boardLandfall(cfg), st.landfallTriggers(cfg)
	loss := board*float64(k) - (board-own)*float64(max(k-extra, 1))
	if loss <= 0 {
		return 0
	}
	return loss * st.expectedLandfalls(c)
}
