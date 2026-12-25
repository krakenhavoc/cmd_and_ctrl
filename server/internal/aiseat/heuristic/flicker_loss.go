package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// flicker_loss.go is Config.OwnFlickerChargesLoss (#8223, bot122): what a
// flicker of the bot's own nontoken permanent costs it.
//
// The permanent comes back as a new object (CR 400.7). Its counters stay
// behind (CR 122.2), and an Aura on it is put into its owner's graveyard
// as a state-based action (CR 704.5m). ownFlickerValue priced the save
// and the repeated enters trigger and charged nothing for these. In
// bot122's 24 games Cloudshift went at the bot's own Soulherder with two
// +1/+1 counters on an opponent's turn with nothing on the stack, +2.57
// (seed 12212107 T9): Soulherder has no enters trigger, so it came back a
// 1/1 and the card bought nothing.
//
// flickerLoss is, in Weights.Power and Weights.Toughness, each +1/+1
// counter on c less each -1/-1 counter (a flicker clears those, which is
// a gain); the whole of permanentValue(c) instead when c's toughness
// without its +1/+1 counters is 0 or less (Hangarback Walker, Walking
// Ballista: "enters with X counters" is X = 0, so it dies); plus
// permanentValue of each Aura the bot controls attached to c. Equipment
// stays on the battlefield (CR 704.5n) and is not charged.
func (st *state) flickerLoss(c *protocol.CardView) float64 {
	if c == nil {
		return 0
	}
	plus, minus := c.Counters["+1/+1"], c.Counters["-1/-1"]
	var v float64
	if isCreature(c) && plus > 0 && effectiveToughness(c)-plus+minus <= 0 {
		v = st.permanentValue(c)
	} else {
		v = (st.w.Power + st.w.Toughness) * float64(plus-minus)
	}
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.Controller != st.me || a.AttachedTo == nil || a.AttachedTo.ID != c.InstanceID || !strings.Contains(a.TypeLine, "Aura") {
			continue
		}
		v += st.permanentValue(a)
	}
	return v
}
