package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// rock_hold_colours.go is Config.RockKeepsHoldColours (data25, #3615
// round 11). RockBeforeAnyHold casts a late rock before a hold's pass
// when the untapped mana less the rock's cost, plus its net mana, still
// covers the dearest held card. That count is blind to colour: on
// Swamp, Mountain and Tropical Island, Azorius Signet costs two, the
// land left feeds it for {W}{U}, and Go for the Throat's {B} with its
// {1} is never there. The hold was lost for a rock the cleanup would
// not have discarded.
//
// With the switch on, a rock that the cleanup would not discard is cast
// only when, paid from the untapped mana and with its own mana added as
// the plan's model adds it (a Signet's {1} input included), every held
// card the bot can pay now is still payable. A rock the cleanup would
// discard keeps the count alone: it is spent either way.

// rockKeepsHoldColours reports whether casting the rock at moves[i]
// leaves every currently payable hold card payable.
func (p *Policy) rockKeepsHoldColours(st *state, moves []legal.Move, i int) bool {
	if !p.cfg.RockKeepsHoldColours {
		return true
	}
	vals := st.generalVals
	mm := p.manaModel(st)
	base := st.manaAvailable(mm)
	line, _, ok := p.lineCandidates(st, moves, vals, []int{i})
	if !ok || len(line) != 1 || line[0].card == nil {
		return false
	}
	rock := line[0]
	// #8009 (ramp_rock_hold.go): Fellwar Stone's colours, read in hand.
	rock.adds = castAddsMana(p.rockWithOpponentColours(st, rock.card), castPurpose(rock.card, decode[castParams](moves[i].Params)), mm)
	for _, h := range p.holdCards(st, moves, vals) {
		if !canPay(base, h.cost) {
			continue
		}
		hc := &planCandidate{index: -1, card: h.card, cost: h.cost, instant: true, annotated: true, class: 3, baseClass: 3}
		if !p.holdLineLeaves(base, line, hc) {
			return false
		}
	}
	return true
}
