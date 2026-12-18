package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fling_kill.go is Config.FlingKills (#6724): a "you may sacrifice another
// creature to deal damage equal to its power" prompt that kills a seat.
//
// Ziatora, the Incinerator's end step asks "sacrifice another creature to
// deal damage equal to its power and make three Treasures?" as an
// own_permanents pick of zero or one (maySacrificeOne). Nothing priced it:
// every answer scored 0, so the enumerator's "choose nothing" won, and in
// #3615's round-11 lost games (judged-2a7bade5-1417-s0) the bot kept a
// 4/4 it could not even attack with while the seat at 2 lived.
//
// With the switch on, a creature whose power reaches an opponent's life
// (a seat that can lose by life and is not shielded from damage) is worth
// flingKillValue less what sacrificing it costs (flingCost), so the
// cheapest creature that kills goes. Any other creature is priced at
// minus that cost, below "choose nothing" at 0, so a pick that kills no
// one is declined as before. Bolg of the North's "another target
// creature" is not matched.
//
// The "when you do" is a reflexive trigger whose target is chosen as it
// goes on the stack, and its prompt ("any target") names no amount, so
// its pick was priced as an undeclared one. The policy notes the source
// and the power of the creature it sacrificed (noteFling) and prices the
// source's next pick that turn as that much damage (flingTargetValue), so
// the damage goes at the seat it kills.

// flingKillReason is the part of the prompt's reason every "fling at any
// target on a sacrifice" card in the catalog shares.
const flingKillReason = "sacrifice another creature to deal damage equal to its power"

// flingKillValue is a kill against what a creature costs to sacrifice:
// far above any permanent's cost, so the kill always wins and the
// cheapest creature that makes it goes.
const flingKillValue = 100

// flingKillPickValue prices one answer to a fling prompt. ok is false for
// any other prompt.
func (p *Policy) flingKillPickValue(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.FlingKills || ch == nil || ch.FromPlayer != st.me {
		return 0, false
	}
	reason := strings.ToLower(ch.Reason)
	if !strings.Contains(reason, flingKillReason) || strings.Contains(reason, "target creature") {
		return 0, false
	}
	var v float64
	for _, id := range named {
		c := st.bf[id]
		if c == nil {
			continue
		}
		v -= st.flingCost(p.cfg, c)
		if isCreature(c) && st.flingKills(c.Power) {
			v += flingKillValue
		}
	}
	return v, true
}

// flingCost is what sacrificing creature c costs the bot: sacrificeLoss
// (which does not discount it for being tapped this turn), plus
// ManaSource for each mana past the first its tap makes, as
// ownPermanentKeep counts a karoo. The board value counts a mana
// creature as one source, so Jegantha's five mana a turn read as cheaper
// than a 4/4 flyer that could not attack.
func (st *state) flingCost(cfg Config, c *protocol.CardView) float64 {
	v := st.sacrificeLoss(cfg, c)
	if n := repeatableMana(c); n > 1 {
		v += st.w.ManaSource * float64(n-1)
	}
	return v
}

// flingKills is whether damage n to one opponent's face ends that seat.
func (st *state) flingKills(n int) bool {
	if n <= 0 {
		return false
	}
	for _, o := range st.opps {
		if o.Eliminated || o.Life <= 0 || o.CantLoseLife || o.NoDamage {
			continue
		}
		if n >= o.Life {
			return true
		}
	}
	return false
}

// flingNote is the power of the creature the policy sacrificed to a fling
// prompt of source's, on one seat's turn.
type flingNote struct {
	seat   string
	turn   int
	source string
	power  int
}

// noteFling records the power of the creature decision d sacrifices to a
// fling prompt, and forgets a note from another turn or one whose pick
// has been made.
func (p *Policy) noteFling(st *state, moves []legal.Move, d aiseat.Decision) {
	if n := p.flung; n != nil && (n.seat != st.me || n.turn != st.turn) {
		p.flung = nil
	}
	if !p.cfg.FlingKills || d.Index < 0 || d.Index >= len(moves) {
		return
	}
	cp := decode[choiceParams](moves[d.Index].Params)
	ch := st.choices[cp.ChoiceID]
	if ch != nil && ch.Kind == choicePickTarget && p.flung != nil && ch.Source == p.flung.source {
		p.flung = nil
		return
	}
	if ch == nil || ch.Kind != choiceOwnPermanents || len(cp.CardIDs) != 1 {
		return
	}
	if _, ok := p.flingKillPickValue(st, ch, cp.CardIDs); !ok {
		return
	}
	if c := st.bf[cp.CardIDs[0]]; c != nil && isCreature(c) {
		p.flung = &flingNote{seat: st.me, turn: st.turn, source: ch.Source, power: max(c.Power, 0)}
	}
}

// flingTargetValue prices the bot's pick for its fling source's reflexive
// trigger as damage equal to the noted power. ok is false for any other
// pick, or with no note this turn.
func (p *Policy) flingTargetValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	n := p.flung
	if !p.cfg.FlingKills || n == nil || n.seat != st.me || n.turn != st.turn || n.power <= 0 ||
		ch == nil || ch.PickTarget == nil || ch.Chooser != st.me || ch.Source != n.source || len(targets) == 0 {
		return 0, false
	}
	entry := &protocol.TargetPurposeView{Damage: n.power}
	v, _ := p.pricedTargetsValue(st, targets, func(targetRef) *protocol.TargetPurposeView { return entry }, nil, st.bf[ch.Source])
	return v, true
}
