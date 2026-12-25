package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// food_fuel.go is #8193's Config.FoodKeptAsFuel: a Food another of the
// bot's rows sacrifices as its cost is not eaten for 3 life.
//
// A Food's own row is the flat ActivateBase (0.50) unless a life-gain
// payoff wants it (food_life.go, #7080), so with two idle mana the bot ate
// one for 3 life at 34, beside Insatiable Frugivore's "{3}{B}, Sacrifice
// X Foods: Creatures you control get +X/+0 and gain menace until end of
// turn" and eleven tokens (judged-44203ade-1183-s2). Closed #7671 had the
// same shape at 51 life beside Gilded Goose's "{T}, Sacrifice a Food: Add
// one mana". #7671's LastManaTapKept keeps a Food only while it is the
// last thing a mana ability can tap.
//
// With the switch, a Food the bot would eat for life waits, below
// passing, while another of its own permanents has an activated or mana
// ability whose sacrifice cost names Foods and lists this one
// (sacrifice_options). The life still comes first in the danger zone, for
// a Food the bot is losing anyway, and when a life-gain payoff prices the
// eating (foodPayoff).

// foodKeptAsFuel reports whether eating src through row waits because it
// fuels another of the bot's rows.
func (p *Policy) foodKeptAsFuel(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	if !p.cfg.FoodKeptAsFuel || src == nil || src.Controller != st.me || !isFoodRow(src, row) ||
		st.myLife() <= st.w.DangerLife || p.dyingAnyway(st, src) > 0 {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		b := &st.view.Battlefield.Cards[i]
		if b.Controller != st.me || b.InstanceID == src.InstanceID || b.Unimplemented {
			continue
		}
		for j := range b.ActivatedAbilities {
			a := &b.ActivatedAbilities[j]
			if fuels(a.SacrificeLabel, a.SacrificeOptions, src) {
				return true
			}
		}
		for j := range b.ManaAbilities {
			a := &b.ManaAbilities[j]
			if fuels(a.SacrificeLabel, a.SacrificeOptions, src) {
				return true
			}
		}
	}
	return false
}

// fuels reports whether a sacrifice cost labelled label, offering opts,
// names Foods and can take src.
func fuels(label string, opts *protocol.LegalTargetsView, src *protocol.CardView) bool {
	return opts != nil && strings.Contains(strings.ToLower(label), "food") && slices.Contains(opts.Cards, src.InstanceID)
}
