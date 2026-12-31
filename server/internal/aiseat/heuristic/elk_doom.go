package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// elk_doom.go is #10439 (data201): an activated ability on the stack that
// makes its pick lose all abilities for good and become a vanilla
// creature (Oko, Thief of Crowns' +1: "Target artifact or creature loses
// all abilities and becomes a green Elk creature with base power and
// toughness 3/3") already answers that pick, so removal cast above it at
// the same permanent buys only a vanilla body and a card.
//
// The +1 declares no purpose, so activationRemoves (#9574) never read it.
// In seed 20110301, round 6 (seq 836–837), atraxa-superfriends activated
// Oko's +1 at Baneslayer Angel and then cast Beast Within at the same
// Angel above it (+9.58, the price it had before the +1): Beast Within
// resolved first, the +1 was countered for no legal target, and the
// Angel's controller got a 3/3 Beast. In round 7 (seq 1051–1055)
// mono-black-aristocrats cast Withering Torment at an Angel of Invention
// that atraxa's +1 was already turning into an Elk (+8.90, against +9.13
// before the +1).
//
// The change lasts (CR 611.2a), it removes the abilities and sets the
// base power and toughness (CR 613.4b), and counters still apply
// on top (CR 613.4c), so a pick with +1/+1 counters is left alone: its
// Elk is more than the vanilla 3/3. Only an opponent's permanent is read,
// so the bot's own and its teammates' keep every save and sacrifice read
// they had. It rides Config.StackActivatedRemoval, as #9574's read does.

// elkDooms reports whether activated stack item it turns c, an opponent's
// permanent and one of its targets, into a vanilla creature for good.
func (st *state) elkDooms(it *protocol.StackItemView, c *protocol.CardView) bool {
	if !st.stackActivatedRemoval || it.Kind != "activated" || c == nil || !st.isOpponent(c.Controller) {
		return false
	}
	if c.Counters["+1/+1"] > 0 {
		return false
	}
	text := it.AbilityText
	if text == "" {
		text = it.Label
	}
	if _, _, ok := elkRowBase(text); !ok {
		return false
	}
	return slices.ContainsFunc(it.Targets, func(ref protocol.TargetRefView) bool { return ref.ID == c.InstanceID })
}
