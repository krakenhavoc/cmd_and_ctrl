package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// one_shot_exile.go is Config.PriceExiledOneShots (#8839): #6666's
// one-shot cast (one_shot_cast.go) also reads a mana ability that exiles
// its source, and lets a card say it enters tapped.
//
// oneShotCard counts a mana ability as spending its source only when it
// sacrifices it, and turns away any card with a static row. Abyssal Lotus
// ("This artifact enters tapped. Descend 8 — {T}, Exile this artifact:
// Add three mana of any one color") is both: its hand view carries
// `exile_self` and the row effects.SelfEntersTapped labels "Enters
// tapped.". Its cast was charged the card in hand, −0.20 below a pass, and
// in data128's four Casual games with the Nauctis preview deck (seeds
// 12811000–003) it was offered 53 times and cast none. Black Tulip is the
// same card with a turn gate.
//
// Exiling the source spends it once, as a sacrifice does, and entering
// tapped takes nothing from a card whose only use is later. Any other
// static or triggered row still keeps the card off the rule, so a card
// worth holding for what else it says is charged as before.

// exiledOneShotCard reports whether c, a card being cast, is a one-shot
// permanent under the wider reading: not a land, a creature or a
// planeswalker, no triggered row and no static row but "Enters tapped",
// and at least one activated or mana ability, every one of which
// sacrifices or exiles it.
func exiledOneShotCard(c *protocol.CardView) bool {
	if c == nil || isLand(c) || isCreature(c) || isType(c, "planeswalker") || !isPermanentSpell(c) {
		return false
	}
	n := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		switch r.Kind {
		case "triggered":
			return false
		case "static":
			if !strings.HasPrefix(r.Label, "Enters tapped") {
				return false
			}
		case "activated":
			if len(c.ActivatedAbilities) > 0 {
				continue // counted below
			}
			if !sacrificesItself(c, r.Label) {
				return false
			}
			n++
		}
	}
	for i := range c.ActivatedAbilities {
		if !c.ActivatedAbilities[i].SacrificeSelf {
			return false
		}
		n++
	}
	for i := range c.ManaAbilities {
		if ab := &c.ManaAbilities[i]; !ab.SacrificeCost && !ab.ExileSelf {
			return false
		}
		n++
	}
	return n > 0
}

// oneShotCast reports whether the cast of c is #6666's one-shot cast:
// oneShotCard, or with Config.PriceExiledOneShots the wider reading.
func (p *Policy) oneShotCast(c *protocol.CardView) bool {
	return oneShotCard(c) || p.cfg.PriceExiledOneShots && exiledOneShotCard(c)
}
