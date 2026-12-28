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
//
// Config.RestrictionAuraPricesWhatItTakes (#9336) prices the Aura on any
// other opponent's creature by what its restrictions take from it, not as
// removal of the whole creature: a Pacified creature keeps its mana and
// activated abilities, its triggers and its statics. Pacifism on a 1/1
// mana dork was priced at 2.24 and on a 0/4 tapper at 2.66, above
// passing, though neither creature lost anything that mattered. Now a
// cast whose every target loses nothing is declined like the one above.

// restrictAuraRe is a static row of an Aura that only restricts its host.
// The wire's row reads "Attached creature can't attack or block."
// (effects.RestrictAttached); the printed "Enchanted creature" is read too.
// #9304 read only the printed wording, so it never fired in a game (#9336).
var restrictAuraRe = regexp.MustCompile(`(?i)^(?:enchanted|attached) creature can't (attack or block|attack|block)(, and its activated abilities can't be activated)?\.?$`)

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
// restrictions at nothing, and (#9336) any other opponent's creature at
// the share of it the restrictions take; idle is true when every target
// is priced at nothing. ok is
// false when the rule does not apply or no target is such a creature,
// which keeps the price auraTargetsValue gave.
func (st *state) restrictionAuraTargetsValue(cfg Config, card *protocol.CardView, targets []targetRef) (v float64, idle, ok bool) {
	if !(cfg.RestrictionAuraSkipsRestricted || cfg.RestrictionAuraPricesWhatItTakes) || !cfg.PriceAuraPurpose || auraPurposeOf(card) != auraHarm || len(targets) == 0 {
		return 0, false, false
	}
	rs, reads := auraRestrictions(card)
	if !reads {
		return 0, false, false
	}
	idle = true
	for _, t := range targets {
		if c := st.bf[t.ID]; cfg.RestrictionAuraSkipsRestricted && t.Kind == "card" && c != nil && c.Controller != st.me && isCreature(c) && alreadyRestricted(c, rs) {
			ok = true
			continue
		}
		tv := st.auraTargetsValue(cfg, auraHarm, []targetRef{t})
		if c := st.bf[t.ID]; cfg.RestrictionAuraPricesWhatItTakes && t.Kind == "card" && c != nil && c.Controller != st.me && isCreature(c) && !st.countsAsMine(c) && !st.mateCard(c) {
			// #9336: the share of its worth the restrictions take.
			ok = true
			share := st.restrictionTakeShare(c, rs)
			if share <= 0 {
				continue
			}
			tv *= share
		}
		idle = false
		v += tv
	}
	return v, idle && ok, ok
}

// restrictionTakeShare is the share of a creature's worth that rs take
// from it (Config.RestrictionAuraPricesWhatItTakes, #9336), on the scale
// CreatureValue prices it with before its multipliers: its body, its rows
// and a mana source's worth.
//
//   - cant_attack takes its attacks: its power and its keywords, less
//     what a {T} ability it would tap for instead is worth (a mana
//     ability's ManaSource, another's RowActivated).
//   - cant_block takes its blocks, its toughness, but only while the bot
//     has a creature that could attack and that the host could block. With
//     none, its blocks stop nothing the bot does.
//   - cant_activate takes its activated rows and its mana abilities.
//
// Its triggered and static rows stay: a Pacified Blood Artist still
// drains. Before, Pacifism on a 1/1 mana dork or a 0/4 tapper was priced
// as removal of the whole creature, above passing, though it took nothing
// either did.
func (st *state) restrictionTakeShare(c *protocol.CardView, rs []string) float64 {
	w := st.w
	attack := w.Power*float64(max(c.Power, 0)) + w.Keyword*keywordBonus(c)
	block := w.Toughness * float64(max(c.Toughness, 0))
	var rows, activated float64
	n := 0
	for _, r := range c.AbilityRows {
		if n >= w.RowCap {
			break
		}
		switch r.Kind {
		case "triggered":
			rows += w.RowTriggered
		case "static":
			rows += w.RowStatic
		case "activated":
			rows += w.RowActivated
			activated += w.RowActivated
		default:
			continue
		}
		n++
	}
	if len(c.ManaAbilities) > 0 {
		activated += w.ManaSource
		rows += w.ManaSource
	}
	whole := max(attack+block, 0.25) + rows
	// A creature whose tap pays for an ability spends its tap there, not
	// on an attack: only the attack's worth beyond that ability is taken.
	var tapUse float64
	for _, m := range c.ManaAbilities {
		if m.TapCost {
			tapUse = w.ManaSource
		}
	}
	for _, a := range c.ActivatedAbilities {
		if a.TapCost {
			tapUse = max(tapUse, w.RowActivated)
		}
	}
	attack = max(attack-tapUse, 0)
	var take float64
	for _, r := range rs {
		switch r {
		case "cant_attack":
			if !hasKeyword(c, "defender") && !slices.Contains(c.Restrictions, r) {
				take += attack
			}
		case "cant_block":
			if !slices.Contains(c.Restrictions, r) && st.blocksMatter(c) {
				take += block
			}
		case "cant_activate":
			if !slices.Contains(c.Restrictions, r) {
				take += activated
			}
		}
	}
	return min(take/whole, 1)
}

// blocksMatter reports whether the bot has a creature that could attack
// host's controller and that host could block.
func (st *state) blocksMatter(host *protocol.CardView) bool {
	for _, c := range st.bf {
		if c.Controller != st.me || !isCreature(c) || c.Power <= 0 || hasKeyword(c, "defender") || hasRestriction(c, "cant_attack") {
			continue
		}
		if couldBlockNow(st, host.Controller, c, host) {
			return true
		}
	}
	return false
}
