package heuristic

import (
	"regexp"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// restriction_aura.go is Config.RestrictionAuraSkipsRestricted (#9304): a
// harm Aura whose every static row only restricts its host (Pacifism,
// "Enchanted creature can't attack or block."; Arrest, which also stops its
// activated abilities) does nothing to a creature that already has each of
// those restrictions, from another Pacifism or its own text.
//
// aura_host.go prices a harm Aura on an opponent's creature as removal of
// it (targetsValue). A Pacified 5/5 is discounted there, since the wire's
// restrictions lower its CreatureValue, but not to nothing: a second
// Pacifism on it was priced at 3.24, above a fresh Pacifism on a 1/1 mana
// dork (2.24), and it beat passing with no other creature to Pacify. With
// the switch on, such a host is priced at nothing, and a cast at no other
// target is declined, so the Aura goes on another creature or stays in
// hand.

// restrictAuraRe is a static row of an Aura that only restricts its host.
var restrictAuraRe = regexp.MustCompile(`(?i)^enchanted creature can't (attack or block|attack|block)(, and its activated abilities can't be activated)?\.?$`)

// auraRestrictions is the set of restrictions card's static rows put on
// its host, as the wire's CardView.Restrictions spells them. ok is false
// unless card has a static row and every one of them reads as only that.
func auraRestrictions(card *protocol.CardView) (out []string, ok bool) {
	for i := range card.AbilityRows {
		r := &card.AbilityRows[i]
		if r.Kind != "static" {
			continue
		}
		m := restrictAuraRe.FindStringSubmatch(strings.TrimSpace(r.Label))
		if m == nil {
			return nil, false
		}
		what := strings.ToLower(m[1])
		if strings.Contains(what, "attack") {
			out = append(out, "cant_attack")
		}
		if strings.Contains(what, "block") {
			out = append(out, "cant_block")
		}
		if m[2] != "" {
			out = append(out, "cant_activate")
		}
	}
	return out, len(out) > 0
}

// alreadyRestricted reports whether c already has every one of rs: a
// defender counts as one that can't attack (CR 702.3b).
func alreadyRestricted(c *protocol.CardView, rs []string) bool {
	for _, r := range rs {
		if slices.Contains(c.Restrictions, r) || r == "cant_attack" && hasKeyword(c, "defender") {
			continue
		}
		return false
	}
	return true
}

// restrictedAuraDeclined is the price of a restriction Aura cast whose
// every target already has what it imposes: below passing, as a cast at
// nothing.
const restrictedAuraDeclined = -0.5

// restrictionAuraTargetsValue prices the targets of a harm Aura spell that
// only restricts, with an opponent's creature that already has each of its
// restrictions at nothing; idle is true when every target is one. ok is
// false when the rule does not apply or no target is such a creature,
// which keeps the price auraTargetsValue gave.
func (st *state) restrictionAuraTargetsValue(cfg Config, card *protocol.CardView, targets []targetRef) (v float64, idle, ok bool) {
	if !cfg.RestrictionAuraSkipsRestricted || !cfg.PriceAuraPurpose || auraPurposeOf(card) != auraHarm || len(targets) == 0 {
		return 0, false, false
	}
	rs, reads := auraRestrictions(card)
	if !reads {
		return 0, false, false
	}
	idle = true
	for _, t := range targets {
		if c := st.bf[t.ID]; t.Kind == "card" && c != nil && c.Controller != st.me && isCreature(c) && alreadyRestricted(c, rs) {
			ok = true
			continue
		}
		idle = false
		v += st.auraTargetsValue(cfg, auraHarm, []targetRef{t})
	}
	return v, idle && ok, ok
}
