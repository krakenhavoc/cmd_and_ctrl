package heuristic

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// departed_source.go is #7629's Config.PriceDepartedSources: a trigger is
// priced by what it does to its pick when its source has already left the
// battlefield.
//
// Omnath, Locus of Rage's death trigger, "3 damage to any target", went at
// a 5/4 Syr Konrad the 3 damage does not kill, with an opposing player open
// (judged-84cbd9a6-1800-s1). target_outcomes.go reads that very text, but
// only of a source on the battlefield, so the pick was priced as removal.
//
// With the switch on, two reads of a trigger's own pick follow its source:
//
//   - the declared rows of the bot's own commander in the command zone,
//     where it goes when it dies, price a pick as a graveyard card's do
//     (trigger_targets.go, death_drain.go);
//   - with no source or no declared row in sight (a token ceases to exist),
//     a plain "N damage to any target" is priced by the damage, as
//     target_outcomes.go prices it for a permanent.

// departedSource is the card a trigger's source became after leaving the
// battlefield: in a graveyard, or with the switch on in the bot's own
// command zone. Nil when the view shows neither.
func (st *state) departedSource(cfg Config, id string) *protocol.CardView {
	if c := st.graveyard[id]; c != nil {
		return c
	}
	if !cfg.PriceDepartedSources || st.seat == nil {
		return nil
	}
	for i := range st.seat.Command.Cards {
		if c := &st.seat.Command.Cards[i]; c.InstanceID == id {
			return c
		}
	}
	return nil
}

// departedDamageValue prices the pick of a "N damage to any target" trigger
// whose source is not on the battlefield and declares no entry for it.
func (p *Policy) departedDamageValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceDepartedSources || ch.Source == "" || st.bf[ch.Source] != nil {
		return 0, false
	}
	src := st.departedSource(p.cfg, ch.Source)
	if src != nil && triggerRowTargets(src, ch.SharedTargetKey) != nil {
		return 0, false
	}
	m := plainDamageLabel.FindStringSubmatch(outcomeLabel(ch, src))
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || n <= 0 {
		return 0, false
	}
	// #10379 (drain_each_pending.go): a seat the bot's own drains
	// already on their way kill takes nothing more from it.
	if st.pickedSeatAlreadyDrained(p.cfg, targets) {
		return 0, true
	}
	entry := &protocol.TargetPurposeView{Damage: n}
	v, _ := p.pricedTargetsValue(st, targets, func(targetRef) *protocol.TargetPurposeView { return entry }, nil, src)
	return v, true
}
