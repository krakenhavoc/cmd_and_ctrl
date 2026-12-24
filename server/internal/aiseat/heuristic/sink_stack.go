package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// sink_stack.go is #6692's Config.SinkWaitsForStack: a mana sink waits
// while anything is on the stack.
//
// #4559 takes a mana sink (an activation that costs only mana and does
// more for more) only when nothing else clears the bar. With a spell on
// the stack, the sorcery-speed casts that would have cleared it are not
// on offer, so the sink was taken in their place: in 30 decision-logged
// games Mirror Entity's {X} was activated with the bot's own Wild Slash,
// Sword of Hearth and Home or Danitha on the stack, spending every land
// the turn plan had kept for Loxodon Warhammer, Boros Charm and Swiftfoot
// Boots; and in the bot's own draw step, an opponent's Smothering Tithe
// trigger on the stack let Mirror Entity and Polukranos's monstrosity
// spend the main phase's mana, which WaitForMain holds only with an empty
// stack. Priority comes back once the item resolves (CR 117.3b), with the
// same sink on offer and the rest of the turn visible, so waiting costs
// nothing.
//
// With the switch on, an untargeted sink waits while the stack is not
// empty, unless an opponent's item on the stack threatens one of the
// bot's permanents: then the activation may be an answer (a toughness
// pump against damage), and it is priced as before. A targeted sink (a
// graveyard exile) is not held either, since it may answer the item,
// unless every item is the bot's own (Config.SinkWaitsOnOwnStack,
// sink_own_stack.go, #7584).

// sinkWaitsForStack reports whether the mana sink m waits for the stack to
// resolve.
func (p *Policy) sinkWaitsForStack(st *state, m legal.Move) bool {
	if !p.cfg.SinkWaitsForStack || m.Kind != legal.KindActivate {
		return false
	}
	if len(st.view.StackItems) == 0 && len(st.view.Stack.Cards) == 0 {
		return false
	}
	ap := decode[activateParams](m.Params)
	if len(ap.Targets) > 0 && !(p.cfg.SinkWaitsOnOwnStack && st.stackAllMine()) {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me {
			continue
		}
		if _, threatened := st.threatsTo(c, p.cfg.RemovalConfidence); threatened {
			return false
		}
	}
	return true
}
