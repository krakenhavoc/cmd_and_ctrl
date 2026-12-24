package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spent_counters.go is Config.StoredCountersMakeTokens (#7150): counters
// that can buy one thing only are spent on it.
//
// Spawning Pit's "{1}, Remove two charge counters from this artifact:
// Create a 2/2 colorless Spawn artifact creature token" was priced at the
// flat ActivateBase less genericCounterValue a counter, 0.00, under every
// bar, so the bot never made a Spawn: in judged-96b6bf79-2199-s0 it passed
// its own end step with six mana, an empty hand and three counters. An
// Ominous Seas' eight counters priced its 8/8 at -1.50.
//
// With the switch, in the bot's own end step and in the end step before
// its turn, such a row gets its counters back in the price and needs only
// PassThreshold. Until then the mana has other uses, and the counters are
// still there. The row:
//
//   - declares a token (`tokens`, or `makes_blocker`);
//   - costs its own source's counters and otherwise mana and taps of a
//     permanent that is no creature: nothing is sacrificed and no blocker
//     is tapped, so the bot's defence only grows;
//   - is the only thing that uses the counters (countersOnlyFor);
//   - leaves the mana of the instants in hand and of the dearest other
//     instant-speed activation on offer.

// countersInUse are kinds whose counters do something where they are.
var countersInUse = []string{"+1/+1", "-1/-1", "loyalty", "defense", "shield", "stun", "time", "fade", "lore", "level"}

// makesTokenOfStoredCounters reports whether m is such an activation, in
// one of the two windows.
func (p *Policy) makesTokenOfStoredCounters(st *state, m legal.Move) bool {
	if !p.cfg.StoredCountersMakeTokens || m.Kind != legal.KindActivate || st.step != "end" || (!st.myTurn && !st.beforeMyUntap) ||
		m.Cost == nil || len(m.Cost.Counters) == 0 {
		return false
	}
	c := *m.Cost
	if c.Life > 0 || c.Loyalty != 0 || c.Hand > 0 || c.Energy > 0 || c.Mill > 0 || c.LibraryExile > 0 || c.Poison > 0 || c.Exert {
		return false
	}
	cp := decode[activateParams](m.Params)
	src := st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me {
		return false
	}
	row := activatedRow(src, cp.AbilityIndex)
	if row == nil || row.Purpose == nil || !row.CounterCostSelf || row.SacrificeSelf || (row.TapCost && isCreature(src)) ||
		(row.Purpose.Tokens <= 0 && !row.Purpose.Declares("makes_blocker")) ||
		len(cp.SacrificeIDs)+len(cp.DiscardIDs)+len(cp.ExileIDs)+len(cp.ExilePermanentIDs)+len(cp.TapIDs)+len(cp.CrewIDs)+len(cp.WaterbendIDs) > 0 {
		return false
	}
	for _, r := range c.Counters {
		if r.CardID.String() != src.InstanceID {
			return false
		}
	}
	return countersOnlyFor(src, row)
}

// countersOnlyFor reports whether the counters row spends have no other
// use on src: no other ability of its spends or counts them. A row that
// only puts more of them there is not a use.
func countersOnlyFor(src *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	kind := strings.ToLower(row.CounterCostKind)
	if kind == "" || slices.Contains(countersInUse, kind) || hasKeyword(src, kind) {
		return false
	}
	word := kind + " counter"
	uses := func(label string) bool {
		for _, s := range strings.FieldsFunc(strings.ToLower(label), func(r rune) bool { return r == ':' || r == '.' }) {
			at := strings.Index(s, word)
			if at < 0 {
				continue
			}
			put := strings.Index(s, "put ")
			if put < 0 || put > at || strings.Contains(s, "remove") || strings.Contains(s, "for each "+word) {
				return true
			}
		}
		return false
	}
	for i := range src.ActivatedAbilities {
		r := &src.ActivatedAbilities[i]
		if r.Index != row.Index && (r.CounterCostN > 0 || uses(r.Label)) {
			return false
		}
	}
	for i := range src.ManaAbilities {
		if uses(src.ManaAbilities[i].Label) {
			return false
		}
	}
	for i := range src.AbilityRows {
		if r := &src.AbilityRows[i]; r.Label != row.Label && uses(r.Label) {
			return false
		}
	}
	return true
}

// storedCountersBack is the price of the counters m spends, given back
// where they have no other use.
func (p *Policy) storedCountersBack(st *state, m legal.Move) float64 {
	if !p.makesTokenOfStoredCounters(st, m) {
		return 0
	}
	v := 0.0
	for _, c := range m.Cost.Counters {
		from := st.bf[c.CardID.String()]
		v += (1 - p.doomedShare(st, from)) * st.w.counterRemovalValue(from, c.Counter, c.N)
	}
	return v
}

// storedCountersNow reports whether m needs only PassThreshold: it makes
// a token of stored counters and leaves the mana the bot could still want
// for its instants and its other activations.
func (p *Policy) storedCountersNow(st *state, moves []legal.Move, m legal.Move) bool {
	if !p.makesTokenOfStoredCounters(st, m) {
		return false
	}
	row := 0
	for i := range moves {
		if moves[i].Source != m.Source && moves[i].Kind == legal.KindActivate && p.instantSpeed(st, moves[i]) {
			row = max(row, st.moveManaCost(moves[i]))
		}
	}
	spent := st.moveManaCost(m)
	return spent == 0 || st.myMana-spent >= p.payableInstantMana(st, moves)+row
}
