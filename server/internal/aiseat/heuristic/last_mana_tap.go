package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// last_mana_tap.go is #7671's Config.LastManaTapKept: a permanent that
// sacrifices itself for a small gain is kept while it is the only thing one
// of the bot's mana abilities can tap.
//
// Hazel of the Rootbloom taps X untapped tokens for X mana. At 36 life the
// bot ate its only Food for 3 life (the flat ActivateBase), and Hazel was
// left with nothing to tap (judged-66ef9675-857-s3). The view lists what
// such an ability can tap (tap_others_options), so the rule needs no card's
// wording: when the source is the last card listed for a mana ability of
// another of the bot's permanents, giving it up also costs a mana source
// (Weights.ManaSource).
//
// Nothing is charged in the danger zone, where the life may matter more, or
// for a source the bot is about to lose anyway. A second permanent the
// ability can tap ends the charge.

// lastManaTapCost is the price of a mana ability of the bot's left with
// nothing to tap once src is sacrificed.
func (p *Policy) lastManaTapCost(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) float64 {
	if !p.cfg.LastManaTapKept || src == nil || row == nil || !row.SacrificeSelf || src.Controller != st.me ||
		st.myLife() <= st.w.DangerLife || p.dyingAnyway(st, src) > 0 {
		return 0
	}
	for i := range st.view.Battlefield.Cards {
		b := &st.view.Battlefield.Cards[i]
		if b.Controller != st.me || b.InstanceID == src.InstanceID || b.Unimplemented {
			continue
		}
		for j := range b.ManaAbilities {
			opts := b.ManaAbilities[j].TapOthersOptions
			if opts != nil && len(opts.Cards) == 1 && slices.Contains(opts.Cards, src.InstanceID) {
				return st.w.ManaSource
			}
		}
	}
	return 0
}
