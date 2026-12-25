package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// put_command_zone.go is Config.PricePutsFromCommandZone (#8324): a put
// onto the battlefield whose candidates are the bot's own commanders in
// the command zone.
//
// The Command Zone (a plane) asks each player who does not control their
// commander whether to put it from the command zone onto the
// battlefield. The prompt says where the picks go (`choose_destination`
// "battlefield"), but valuePutOntoBattlefield knew only the bot's hand,
// so the command-zone candidates fell through to "choose cards" at 0.5
// for every answer and the enumerator's first, "choose nothing", stood:
// in bot139's 24 Planechase games all 4 such prompts declined a free
// commander (seeds 1390002, 1390100 and 1390203).
//
// A commander named is priced by putGain, as a card put from hand is:
// what it resolves into, for no mana. One left in the command zone keeps
// nothing, unlike a hand card's handKeepValue: it is still castable, but
// only for its cost and its tax, which the put saves.

// commandZonePuts is the bot's own commanders in its command zone, by
// instance ID, or nil with the switch off.
func (p *Policy) commandZonePuts(st *state) map[string]*protocol.CardView {
	if !p.cfg.PricePutsFromCommandZone || st.seat == nil {
		return nil
	}
	var out map[string]*protocol.CardView
	for i := range st.seat.Command.Cards {
		c := &st.seat.Command.Cards[i]
		if !c.IsCommander || c.Owner != st.me {
			continue
		}
		if out == nil {
			out = make(map[string]*protocol.CardView)
		}
		out[c.InstanceID] = c
	}
	return out
}
