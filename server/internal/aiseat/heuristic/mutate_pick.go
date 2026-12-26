package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mutate_pick.go is Config.PriceMutateOverUnder (#8569, data116): a
// mutating creature spell's "Mutate: put X over or under Y?" (CR
// 702.140c, game/mutate.go askMutateOverUnderLocked). The merged
// creature has the topmost component's characteristics and every
// component's abilities, so the answer turns on whose printed body,
// name and types the creature keeps. No reader priced it: both answers
// scored "unrecognised choice", and the first, Over, always won. Seed
// 11600903's turn 11 put Llanowar Elves (1/1) over Trostani, Selesnya's
// Voice (2/5), so the bot's commander became a 1/1.
//
// With the switch on, Over is the mutating card's printed power and
// toughness at the body weights and Under is the host's. Over also loses
// the bot's other permanent of the same legendary name, which the legend
// rule takes once the merged creature has that name. A face-down host,
// or a prompt whose spell or host isn't in the view, keeps the old
// answer. Off (the baseline and the arena's
// `heuristic-without:PriceMutateOverUnder`), Over is always chosen.

const (
	mutateQuestionPrefix = "Mutate: put "
	mutateOverPrefix     = "Over:"
	mutateUnderPrefix    = "Under:"
)

// mutateOverUnderValue prices one answer to the bot's own mutate
// question. ok is false with the switch off or for any other prompt.
func (p *Policy) mutateOverUnderValue(st *state, ch *protocol.PendingChoiceView, index *int) (float64, string, bool) {
	if !p.cfg.PriceMutateOverUnder || ch == nil || index == nil || *index < 0 || *index >= len(ch.PickOptions) {
		return 0, "", false
	}
	if ch.Chooser != st.me || !strings.HasPrefix(ch.Reason, mutateQuestionPrefix) {
		return 0, "", false
	}
	top, host := st.mutateParts(ch.Source)
	if top == nil || host == nil || host.FaceDown {
		return 0, "", false
	}
	label := ch.PickOptions[*index].Label
	switch {
	case strings.HasPrefix(label, mutateOverPrefix):
		v := st.mutateBody(top)
		if other := st.sameLegendBesides(top, host.InstanceID); other != nil {
			v -= st.permanentValue(other)
			return v, fmt.Sprintf("mutate: over, though the legend rule takes %s", other.Name), true
		}
		return v, fmt.Sprintf("mutate: over, %s's %d/%d body", top.Name, top.Power, top.Toughness), true
	case strings.HasPrefix(label, mutateUnderPrefix):
		return st.mutateBody(host), fmt.Sprintf("mutate: under, %s keeps its %d/%d body", host.Name, host.Power, host.Toughness), true
	}
	return 0, "", false
}

// mutateParts is the mutating spell's card on the stack and the
// battlefield creature it targets, nil when either is not in the view.
func (st *state) mutateParts(spellID string) (top, host *protocol.CardView) {
	top = st.stackCard(spellID)
	if top == nil {
		return nil, nil
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.SourceCardID != spellID || len(it.Targets) != 1 {
			continue
		}
		return top, st.bf[it.Targets[0].ID]
	}
	return nil, nil
}

// mutateBody is a printed body at the policy's body weights.
func (st *state) mutateBody(c *protocol.CardView) float64 {
	return float64(c.Power)*st.w.Power + float64(c.Toughness)*st.w.Toughness
}

// sameLegendBesides is the bot's other permanent named as legendary card c
// is, besides the one with instance id except, or nil.
func (st *state) sameLegendBesides(c *protocol.CardView, except string) *protocol.CardView {
	if !strings.Contains(c.TypeLine, "Legendary") || c.Name == "" {
		return nil
	}
	for i := range st.view.Battlefield.Cards {
		o := &st.view.Battlefield.Cards[i]
		if o.InstanceID != except && o.Controller == st.me && o.Name == c.Name && !o.FaceDown {
			return o
		}
	}
	return nil
}
