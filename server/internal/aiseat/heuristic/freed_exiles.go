package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// freed_exiles.go is Config.ChargeFreedExiles (#9468, data137): the bot's
// own permanent that holds an opponent's card in exile "until this leaves
// the battlefield" is worth, to keep, what its leaving gives back.
//
// Seed 13570501, turn 10: The Eldest Reborn took two creatures of the bot's,
// and it gave up Bronzebeak Foragers first, a 3/4 that held an opponent's
// Florian, Voldaren Scion in exile, over Charismatic Conqueror, a 0/1 under
// Darksteel Mutation. Florian came straight back. The exile was priced once,
// as the Foragers were cast (enter_exile_each.go), and never again.
//
// The view lists each such return (CR 610.3) in delayed_triggers: a record
// with no step and no event, whose source is the holder and whose card is
// in exile. A token exiled this way has ceased to exist and has no record
// to act on (CR 111.7). exiled_with is not read: an imprint is "exiled with"
// its source too, and stays exiled when the source leaves.
//
// The charge is part of what a sacrifice, a cost or a pick gives up, and of
// what the holder's death in combat costs (ownHeldValue, beside the card a
// Sower holds).

// freedExiles is what c's leaving the battlefield gives its opponents back:
// each card at its board value on its owner's side, a card that goes to
// hand at a card in hand. Zero with the switch off, for a permanent the bot
// does not control, and for a card of the bot's own or its teammate's.
func (st *state) freedExiles(cfg Config, c *protocol.CardView) float64 {
	if !cfg.ChargeFreedExiles || c == nil || c.Controller != st.me || st.view == nil {
		return 0
	}
	var v float64
	for i := range st.view.DelayedTriggers {
		d := &st.view.DelayedTriggers[i]
		if d.Source != c.InstanceID || d.At != "" || len(d.On) > 0 {
			continue
		}
		label := strings.ToLower(d.Label)
		for _, id := range d.Cards {
			x := st.exile[id]
			if x == nil || x.Owner == "" || x.Owner == st.me || st.mate(x.Owner) {
				continue
			}
			if e := st.evals[x.Owner]; e != nil && e.Eliminated {
				continue
			}
			switch {
			case strings.Contains(label, "graveyard"):
			case strings.Contains(label, "owner's hand"):
				v += st.w.Hand
			default:
				v += st.freedWorth(x)
			}
		}
	}
	return v
}

// freedWorth is exiled card x at its board value once it is back on the
// battlefield: untapped, with no counters but a planeswalker's printed
// loyalty.
func (st *state) freedWorth(x *protocol.CardView) float64 {
	back := *x
	back.Controller = x.Owner
	back.Tapped, back.SummoningSick, back.Counters = false, false, nil
	if isType(&back, "planeswalker") && back.StartingLoyalty > 0 {
		back.Counters = map[string]int{"loyalty": back.StartingLoyalty}
	}
	return st.permanentValue(&back)
}
