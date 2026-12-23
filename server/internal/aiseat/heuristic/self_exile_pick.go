package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// self_exile_pick.go is Config.SelfExilePickSkipsSource (#7577): a trigger
// of the bot's own whose source is in its graveyard, and whose effect exiles
// that source before it returns the target, gets nothing back when the
// target is the source itself.
//
// Greenwarden of Murasa's dies trigger reads "you may exile it. If you do,
// return target card from your graveyard to your hand". The Greenwarden is
// in the graveyard when the trigger goes on the stack, so it is a legal
// pick, and as the most expensive card there it was the pick `targetsValue`
// liked best (bot40, seed 7750011 turn 10, over Mulldrifter and Necrotic
// Ooze). The exile then moves the target out of the graveyard, so nothing
// returns (CR 608.2b): the bot exiled its Greenwarden for nothing in 4 of
// the audit's 11 dies triggers.
//
// The row declares no purpose, so the exile is read from the trigger's
// label, the second field of its shared target key from the end. A label
// that exiles "it" or "this" and then returns a card is the shape.

// selfExilePickValue prices a pick that includes the source of a trigger
// that exiles that source first: the source is worth nothing, and the rest
// of the pick its ordinary price. False when the switch is off, the trigger
// is not of that shape, or the source is not among the picks.
func (p *Policy) selfExilePickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.SelfExilePickSkipsSource || ch == nil || ch.PickTarget == nil || ch.Source == "" {
		return 0, false
	}
	if !st.inOwnGraveyard(ch.Source) || !exilesItsSourceFirst(ch.SharedTargetKey) {
		return 0, false
	}
	rest := make([]targetRef, 0, len(targets))
	for _, t := range targets {
		if t.ID != ch.Source {
			rest = append(rest, t)
		}
	}
	if len(rest) == len(targets) {
		return 0, false
	}
	return st.targetsValue(p.cfg, rest), true
}

// inOwnGraveyard reports whether card id is in the bot's own graveyard.
func (st *state) inOwnGraveyard(id string) bool {
	if st.seat == nil {
		return false
	}
	for i := range st.seat.Graveyard.Cards {
		if st.seat.Graveyard.Cards[i].InstanceID == id {
			return true
		}
	}
	return false
}

// exilesItsSourceFirst reads a shared target key
// ("oracle|triggered|index|label|step") for a label that exiles its own
// source and then returns a card: "Greenwarden of Murasa — exile it and
// return a card from your graveyard to your hand".
func exilesItsSourceFirst(key string) bool {
	parts := strings.Split(key, "|")
	if len(parts) < 2 {
		return false
	}
	label := strings.ToLower(parts[len(parts)-2])
	if _, rest, ok := strings.Cut(label, " — "); ok {
		label = rest
	}
	for _, self := range []string{"exile it ", "exile this "} {
		if i := strings.Index(label, self); i >= 0 && strings.Contains(label[i:], "return") {
			return true
		}
	}
	return false
}
