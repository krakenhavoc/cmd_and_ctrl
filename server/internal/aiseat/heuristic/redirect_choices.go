package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// redirect_choices.go is #6764's Config.PriceRedirectChoices: two prompts
// that ask which way an effect cuts on a permanent already chosen, and
// that every answer of which used to score the same ("unrecognised
// choice"), so the bot took the first.
//
//   - A "retarget" prompt (CR 115.7, Deflecting Swat's "you may choose
//     new targets for target spell or ability"). The enumerator lists
//     "leave the target unchanged" first, so in round 13's games the bot
//     cast a free Deflecting Swat at an opponent's Unexplained Absence
//     aimed at its own permanent and then left the target where it was,
//     twice. The prompt now names the item and the slot (`retarget_item`,
//     `retarget_slot`). For an opponent's item, an answer is priced by
//     what the item does to the target it ends with, as the bot's own
//     pick of that target would be (targetsValue): an opposing permanent
//     or player is a gain, the bot's own permanent or the bot a loss.
//     Leaving it unchanged is priced at the target it has now. The bot's
//     own item is not priced here: it was aimed by the bot's own pick.
//   - Merrow Reejerey's and Gandalf the Grey's "tap or untap that
//     permanent", which names the permanent as its subject. "Tap it" was
//     answered 10 times out of 10. An opponent's permanent is tapped (a
//     blocker stops, a land's mana is spent) and the bot's own is
//     untapped (a land or a creature comes back).

// choiceRetarget is the retarget kind on the wire (game.PendingChoiceRetarget).
const choiceRetarget = "retarget"

// retargetValue prices one answer to a retarget prompt. ok is false when
// the Config does not price it, the prompt names no item the view shows,
// or the item is the bot's own.
func (st *state) retargetValue(cfg Config, ch *protocol.PendingChoiceView, targets []targetRef) (float64, string, bool) {
	if !cfg.PriceRedirectChoices || ch == nil || ch.RetargetItem == "" || st.view == nil {
		return 0, "", false
	}
	var item *protocol.StackItemView
	for i := range st.view.StackItems {
		if st.view.StackItems[i].ID == ch.RetargetItem {
			item = &st.view.StackItems[i]
			break
		}
	}
	if item == nil || item.Controller == st.me {
		return 0, "", false
	}
	if len(targets) == 0 {
		// Unchanged: what the item does to the target it has now.
		if ch.RetargetSlot < 0 || ch.RetargetSlot >= len(item.Targets) {
			return 0, "", false
		}
		cur := item.Targets[ch.RetargetSlot]
		if st.retargetTargetGone(ch, cur) {
			// #10449: the target has left; the item does nothing to it.
			return 0, "retarget: leave it (its target is gone)", true
		}
		return st.targetsValue(cfg, []targetRef{{Kind: cur.Kind, ID: cur.ID}}), "retarget: leave it", true
	}
	return st.targetsValue(cfg, targets), "retarget: turn it on an opponent", true
}

// retargetTargetGone is #10449 (data203, seed 20310102, seq 1489): the
// item's current target is a card that has left the battlefield and the
// stack, while every card the prompt offers as a new target is on the
// battlefield, so the slot wants a permanent and the one it names is gone.
// A Reality Shift had exiled the Butcher of Malakir an opponent's Beast
// Within was aimed at; the card keeps its id in exile, so "leave it" was
// priced as a pick of an exiled card (cardTargetValue's #3259 read, +4.98)
// over turning Beast Within on an opponent's permanent, and Beast Within
// was countered for no legal target. A prompt that offers a card in a
// graveyard or exile is left alone: its slot may want such a card.
func (st *state) retargetTargetGone(ch *protocol.PendingChoiceView, cur protocol.TargetRefView) bool {
	if cur.Kind != "card" || st.bf[cur.ID] != nil || st.stack[cur.ID] != nil || st.stackItem(cur.ID) != nil {
		return false
	}
	if ch.PickTarget == nil || len(ch.PickTarget.Cards) == 0 {
		return false
	}
	for _, id := range ch.PickTarget.Cards {
		if st.bf[id] == nil {
			return false
		}
	}
	return true
}

// tapOrUntapQuestion is the question of a tap-or-untap option pick
// (effects.TapOrUntapPermanent).
const tapOrUntapQuestion = "tap or untap that permanent"

// tapOrUntapValue prices branch index of a "tap or untap that permanent"
// option pick by whose permanent its subject is. ok is false when the
// Config does not price it or the prompt is another one.
func (st *state) tapOrUntapValue(cfg Config, ch *protocol.PendingChoiceView, index *int) (float64, string, bool) {
	if !cfg.PriceRedirectChoices || ch == nil || ch.Subject == nil || index == nil ||
		*index < 0 || *index >= len(ch.PickOptions) || !strings.Contains(ch.Reason, tapOrUntapQuestion) {
		return 0, "", false
	}
	label := strings.ToLower(strings.TrimSpace(ch.PickOptions[*index].Label))
	untap := strings.HasPrefix(label, "untap")
	if !untap && !strings.HasPrefix(label, "tap") {
		return 0, "", false
	}
	controller := ch.Subject.Controller
	if c := st.bf[ch.Subject.InstanceID]; c != nil {
		controller = c.Controller
	}
	if (controller == st.me) == untap {
		return 1, "tap theirs, untap our own", true
	}
	return 0, "tap theirs, untap our own", true
}

// redirectPickValue prices one pick whose entry declares a redirect
// (TargetPurpose.Redirects: Deflecting Swat, Misdirection, Bolt Bend):
// the cast changes the targets of the picked spell or ability, so it is
// worth what that item would do to the bot through the targets it has
// now, which moving them saves: its own creature or permanent at what
// losing it costs, the bot itself at SelfTargetPenalty, its own spell at
// what a counter of it costs. An item with no targets, the bot's own,
// or one already aimed only at opponents, gives nothing to move. Before
// #6764 the pick was priced as a counter of the item, so round 13's
// Deflecting Swat was cast at an opponent's Damnation (+29.26). False
// when the Config does not price it or the entry declares no redirect.
func (st *state) redirectPickValue(cfg Config, t targetRef, e *protocol.TargetPurposeView) (float64, bool) {
	if !cfg.PriceRedirectChoices || e == nil || !e.Redirects || t.Kind == "player" {
		return 0, false
	}
	it := st.stackItem(t.ID)
	if it == nil || it.Controller == st.me || len(it.Targets) == 0 {
		return 0, true
	}
	var v float64
	for _, r := range it.Targets {
		switch {
		case r.Kind == "player":
			if r.ID == st.me {
				v += cfg.SelfTargetPenalty
			}
		case st.bf[r.ID] != nil:
			// What losing it costs: the bot's own creature or permanent.
			if c := st.bf[r.ID]; c.Controller == st.me {
				if isCreature(c) {
					v += st.w.CreatureValue(c)
				} else {
					v += st.permanentValue(c)
				}
			}
		case st.stack[r.ID] != nil:
			// A counter aimed at the bot's own spell.
			if st.stack[r.ID].Controller == st.me {
				v += cfg.CounterValue * 2
			}
		}
	}
	return v, true
}
