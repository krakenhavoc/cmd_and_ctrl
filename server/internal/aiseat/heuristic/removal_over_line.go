package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// removal_over_line.go is judged146's (#10212) third option for
// Config.HoldRemovalMana (#6770): in the bot's own main phase, held
// instant removal worth more than the whole line the decision starts is
// cast now when that line would spend its mana and holdUp has not kept
// it open.
//
// hold_removal.go sets instant removal aside for an opponent's turn, so
// it is not this window's best move. holdUp then weighs keeping its mana
// open, at holdRemovalShare (half) of its price, against the line: the
// card is not lost when the mana is spent, only this round's cast. When
// the half loses, the line was played, and nothing weighed the line
// against the removal's cast now at its whole price. In judged146's
// seed 14610105 (round 6, seq 1141) esper-control held Utter End at
// mono-red's Purphoros, God of the Forge (+16.79), weighed its mana at
// +8.40, and cast Sheoldred, the Apocalypse (+10.54) with it: the
// removal was neither cast nor held. Seeds 14610305 (seq 543, Infernal
// Grasp at Polygoyf +11.91 under Nightmare Shepherd +5.91) and 14610302
// (seq 1657, Withering Torment at Ulvenwald Hydra +19.22 under a +11.64
// plan of Arvinox and Llanowar Elves) were the same.
//
// So when holdUp keeps the decision because no hold wins, the best held
// removal on offer is cast in its place when
//   - its price is more than removalNowMargin above what the line is
//     worth (the line is d, or the casts this turn of the plan it
//     starts). A removal worth a little more than a development is
//     held, or the development made: the blind judges of the strength
//     suite chose so in each of the nine positions where a margin of the
//     window's bar alone cast the removal (judged-ac717378-377-s2: Swords
//     to Plowshares at Betor +6.63 over a face-down Hooded Hydra +6.31;
//     the widest of them was 3.72). The three judged146 windows clear
//     it by 6.00 to 7.58;
//   - its mana can be paid now, and the line, paid in order, leaves it
//     short (holdLineLeaves, as holdUp reads a hold). A line that leaves
//     the removal castable keeps it held for the opponents' turns, as
//     #6596 has it;
//   - the line casts no other face of the same card;
//   - and when the line keeps other holds' mana open (holdUp then keeps
//     the line), the removal's cast keeps each of them open too. In
//     judged-72a61490-1086-s1 Lightning Greaves (+0.50) leaves W and G
//     for Path to Exile and a Fog on the opponents' turns but not the
//     mana of Chaos Warp (+9.78), and the blind judge kept the Greaves:
//     Chaos Warp now would spend the Path's and the Fog's mana. In
//     judged146's seed 14610505 (round 8, seq 1541) Atraxa (+11.29) kept
//     Heroic Intervention's {1}{G} and stranded Swords to Plowshares at
//     Ghalta, Stampede Tyrant (+17.54); the Swords keeps it as well.
//
// A sweep the sweep hold keeps (#9818, sweep_hold.go) is not cast here
// (#10404): the owner's rule is "play the line, sweep a round later", and
// the card is not lost. In look50's seed 505000100 (round 12, seq 2202)
// esper-control overloaded Cyclonic Rift (+11.58) in its own precombat
// main over Divination and Gray Merchant (+5.38), the cast the hold is
// there to stop. Its own windows (the end step before the bot's turn,
// tapped-out counter seats, a big attack, a kill it opens) let it go.
//
// The removal's price, the hold's share and the bar are unchanged; the
// window after it plans what is left of the turn again.

// removalNowMargin is how much more than the line held removal must be
// worth to be cast in its place (see the file comment).
const removalNowMargin = 5.0

// removalOverLine returns the held removal to cast in d's place, and
// true, or d and false. lineCands and lineVal are the line's, as holdUp
// read them; base is the mana there is now and lineBase what the line
// pays from. kept are the holds whose mana the line keeps open (nil when
// it keeps none).
func (p *Policy) removalOverLine(st *state, moves []legal.Move, d aiseat.Decision, lineCands []*planCandidate, lineVal float64, base, lineBase []manaUnit, kept []keptHold) (aiseat.Decision, bool) {
	vals := st.generalVals
	if !p.cfg.HoldRemovalMana || !p.cfg.HoldInstantRemoval || !st.sorcerySpeed || !st.myTurn || len(st.view.StackItems) > 0 ||
		len(vals) != len(moves) || len(lineCands) == 0 {
		return d, false
	}
	best := -1
	for i, m := range moves {
		v := vals[i]
		if m.Kind != legal.KindCast || !planEligible(m) || v <= lineVal+max(removalNowMargin, p.cfg.PassThreshold) || (best >= 0 && v <= vals[best]) {
			continue
		}
		cp := decode[castParams](m.Params)
		if cp.FromZone != "" && cp.FromZone != "hand" {
			continue
		}
		card := st.castCard(cp)
		if card == nil || !isType(card, "instant") || isPermanentSpell(card) || !p.holdsRemoval(st, m) {
			continue
		}
		if st.heldSweepCast(m) && p.holdsInstantSweep(st, m, p.liveCombat(st, st.inCombatWithMe)) {
			// #10404: a sweep the sweep hold keeps (#9818) waits for the
			// end step before the bot's turn, not for this main phase.
			continue
		}
		same := false
		for _, c := range lineCands {
			if c.card != nil && sameCard(c.card, card) {
				same = true
				break
			}
		}
		if same {
			continue
		}
		cost, ok := st.planCastCost(m, card, cp)
		if !ok || cost.total() == 0 || !canPay(base, cost) {
			continue
		}
		hc := &planCandidate{index: i, move: m, card: card, value: v, cost: cost, instant: true, annotated: true, class: 3, baseClass: 3}
		if p.holdLineLeaves(lineBase, lineCands, hc) {
			continue
		}
		if !p.keepsKeptHolds(base, hc, card, kept) {
			continue
		}
		best = i
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("held removal now, not stranded by the line: %s (+%.2f) over %s", moves[best].Label, vals[best], d.Reason)}, true
}

// keptHold is a hold card whose mana the line keeps open, as a plan
// candidate for its reserve.
type keptHold struct {
	cand *planCandidate
	card *protocol.CardView
}

// keptHolds are the hold cards among holds whose mana the line
// (lineCands, paid from lineBase) keeps open, each read on its own as
// holdUp reads an anchor.
func (p *Policy) keptHolds(st *state, holds []holdCard, base, lineBase []manaUnit, lineCands []*planCandidate) []keptHold {
	var out []keptHold
	for _, a := range holdAnchors(holds) {
		if a.also != nil || !canPay(base, a.cost) || p.holdLosesMana(st, a.cost) {
			continue
		}
		hc := &planCandidate{index: -1, card: a.card, cost: a.cost, instant: true, annotated: true, class: 3, baseClass: 3}
		if p.holdLineLeaves(lineBase, lineCands, hc) {
			out = append(out, keptHold{cand: hc, card: a.card})
		}
	}
	return out
}

// keepsKeptHolds reports whether casting the removal rc (the card
// removal) leaves the mana of the kept holds other than the removal, all
// of them together.
func (p *Policy) keepsKeptHolds(base []manaUnit, rc *planCandidate, removal *protocol.CardView, kept []keptHold) bool {
	line := []*planCandidate{rc}
	var last *planCandidate
	for _, k := range kept {
		if sameCard(k.card, removal) {
			continue
		}
		if last != nil {
			line = append(line, last)
		}
		last = k.cand
	}
	return last == nil || p.holdLineLeaves(base, line, last)
}
