package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// left_source_payoff.go is Config.SacrificePayoffReadsLeftSource
// (#7771): a "you may sacrifice … When you do, …" prompt whose source
// left the battlefield before its own ability resolved.
//
// Grist, the Hunger Tide's −2 from 2 loyalty takes Grist to 0, and it is
// put into its owner's graveyard (CR 704.5i) before the ability
// resolves. The ability resolves anyway (CR 113.7a). In data63's seed
// 7950500 the bot activated it to destroy a third seat's Gisela, Blade
// of Goldnight with Zulaport Cutthroat (+7.96), then answered its prompt
// "choose nothing": sacrifice_payoff.go and row_sacrifice_payoff.go read
// the payoff from the prompt's source on the battlefield, Grist was not
// there, and every answer scored "unrecognised choice".
//
// The ability's source is then read from its last known information
// (CR 608.2h): the bot's own graveyard or exile view of the same card,
// which keeps its ability rows and their declarations, while an ability
// the bot controls from that card is still on the stack. That is the
// item asking the prompt.

// leftSourcePayoff is the SacrificePayoff of a prompt whose source has
// left the battlefield, read from its last known information, and that
// source; nil when the prompt is not one, the switch is off, or the
// source is on the battlefield (sacrificePayoffRow and
// activatedSacrificePayoff read that).
func (p *Policy) leftSourcePayoff(st *state, ch *protocol.PendingChoiceView) (*protocol.SacrificePayoffView, *protocol.CardView) {
	if !p.cfg.SacrificePayoffReadsLeftSource || ch == nil || ch.ChooseMin != 0 || ch.ChooseMax != 1 || st.bf[ch.Source] != nil {
		return nil, nil
	}
	src := st.leftSource(ch.Source)
	if src == nil || !st.ownAbilityOnStack(ch.Source) {
		return nil, nil
	}
	for _, r := range src.AbilityRows {
		if r.Purpose == nil || r.Purpose.SacrificePayoff == nil {
			continue
		}
		switch r.Kind {
		case "triggered":
			return r.Purpose.SacrificePayoff, src
		case "activated":
			if p.cfg.PriceRowSacrificePayoffs {
				return r.Purpose.SacrificePayoff, src
			}
		}
	}
	return nil, nil
}

// leftSource is the bot's own card id in its graveyard or in exile.
func (st *state) leftSource(id string) *protocol.CardView {
	if st.seat != nil {
		for i := range st.seat.Graveyard.Cards {
			if c := &st.seat.Graveyard.Cards[i]; c.InstanceID == id {
				return c
			}
		}
	}
	for i := range st.view.Exile.Cards {
		if c := &st.view.Exile.Cards[i]; c.InstanceID == id && c.Owner == st.me {
			return c
		}
	}
	return nil
}

// ownAbilityOnStack reports whether an ability the bot controls from
// card id is on the stack.
func (st *state) ownAbilityOnStack(id string) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.SourceCardID == id && it.Controller == st.me && it.Kind != "spell" {
			return true
		}
	}
	return false
}
