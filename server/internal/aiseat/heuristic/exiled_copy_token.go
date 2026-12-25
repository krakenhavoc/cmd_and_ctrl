package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exiled_copy_token.go is #8194's Config.PriceExiledCopyTokens: a row of
// the bot's own that makes a token copy of a creature card exiled with its
// source is worth that copy, not the flat token price.
//
// Mimic Vat's "{3}, {T}: Create a token that's a copy of a card exiled with
// this artifact. It gains haste. Exile it at the beginning of the next end
// step." declares one creature token and nothing about the card under it,
// so it was +0.50 whatever was imprinted, and as a mana sink it was taken
// last and almost never: once in 188 offers in bot117's 24 precon games. In
// seed 11700205, round 14, End-Raze Forerunners was under it, heads-up
// against a seat at 9 life with twelve sources open, and the bot cast
// Common Crook and drew a card with Arch of Orazca instead of the hasty
// 7/7 that pumps every other attacker.
//
// A copy that gains haste and is exiled at the next end step is an
// unearth (graveyard_return.go): its attack this turn (hasteAttackValue,
// zero outside the bot's own turn before combat) and what the card does as
// it enters (entersValue). A copy that stays (Soul Foundry) is the
// permanent, priced as a return to the battlefield is (resolvedValueFor).
// The best creature card exiled with the source sets the price; a
// noncreature one, or none, leaves the row's other prices alone.

// exiledCopyTokenValue prices row, an activated row of the bot's own src
// that copies a card exiled with src. False when the Config or the row does
// not price one, or no creature card is exiled with src.
func (p *Policy) exiledCopyTokenValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) (float64, string, bool) {
	if !p.cfg.PriceExiledCopyTokens || src == nil || row == nil || src.Controller != st.me || st.view == nil {
		return 0, "", false
	}
	temporary, ok := exiledCopyRow(src, row)
	if !ok {
		return 0, "", false
	}
	best, found := 0.0, false
	for i := range st.view.Exile.Cards {
		c := &st.view.Exile.Cards[i]
		if c.ExiledWith != src.InstanceID || !isCreature(c) {
			continue
		}
		copied := *c
		copied.Controller, copied.Owner = st.me, st.me
		ps := cardPurpose(&copied)
		var v float64
		if temporary {
			copied.Abilities = append(append([]string(nil), c.Abilities...), "haste")
			copied.SummoningSick, copied.Tapped = false, false
			v = p.hasteAttackValue(st, &copied) + p.entersValue(st, &copied, ps)
		} else {
			v = p.resolvedValueFor(st, &copied, 0, ps, false, false)
		}
		if !found || v > best {
			best, found = v, true
		}
	}
	if !found {
		return 0, "", false
	}
	if temporary {
		return best, "activate (a hasty copy of the exiled card: its attack and its enters effect)", true
	}
	return best, "activate (a copy of the exiled card)", true
}

// exiledCopyRow reports whether row's label makes a token copy of a card
// exiled with src, and whether that copy gains haste and leaves at the next
// end step.
func exiledCopyRow(src *protocol.CardView, row *protocol.ActivatedAbilityView) (temporary, ok bool) {
	cost, effect, cut := strings.Cut(strings.ToLower(row.Label), ": ")
	if !cut || strings.Contains(cost, "exile") || !strings.Contains(effect, "token that's a copy of") {
		return false, false
	}
	name := strings.ToLower(src.Name)
	if !strings.Contains(effect, "exiled with this") && !strings.Contains(effect, "the exiled card") &&
		(name == "" || !strings.Contains(effect, "exiled with "+name)) {
		return false, false
	}
	temporary = strings.Contains(effect, "haste") &&
		(strings.Contains(effect, "at the beginning of the next end step") || strings.Contains(effect, "at end of turn"))
	return temporary, true
}
