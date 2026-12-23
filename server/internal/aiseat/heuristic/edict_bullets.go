package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// edict_bullets.go is Config.EmptyEdictBullets (data35).
//
// A modal spell's edict bullet ("Target player sacrifices an enchantment
// of their choice.") declares no purpose, so its player pick is priced
// as any pick of an opponent is (targetsValue's bet on damage at a
// player). That price stands whether or not the player controls anything
// the bullet can take. data35 (cube 835104 A, turn 7, ta11c-14-wug):
// Dromoka's Command's sacrifice at a player with no enchantment and the
// fight came to +9.75, over the +1/+1 counter on Undercover Crocodelf
// and the same fight at +8.35. The bullet did nothing; the counter
// would have stayed on a 6/6 that survived the fight.
//
// With the switch on, a cast's pick of a player in a chosen mode whose
// bullet reads "Target player/opponent sacrifices a(n) <kind> ..." is
// worth nothing when that player controls no permanent of that kind: a
// player sacrifices only what they control. The kind
// is read off the bullet: a card type, "permanent" or "nonland
// permanent", with "nontoken" and "attacking" read too, and "or"
// between kinds (Umbral Juke's "creature or planeswalker"). A bullet the
// reader does not understand keeps its price.

var edictBulletRe = regexp.MustCompile(`(?i)^target (?:player|opponent) sacrifices an? ([a-z ]+?)(?: of their choice| they control|\.|,)`)

// edictKindMatches reports whether permanent c is of the kind an edict
// bullet names, and whether the kind was understood at all.
func edictKindMatches(kind string, c *protocol.CardView) (match, understood bool) {
	for _, alt := range strings.Split(kind, " or ") {
		words := strings.Fields(alt)
		if len(words) == 0 {
			return false, false
		}
		ok := true
		for _, w := range words {
			switch w {
			case "nontoken":
				ok = ok && !c.IsToken
			case "attacking":
				ok = ok && c.AttackingTarget != ""
			case "nonland":
				ok = ok && !isLand(c)
			case "permanent":
			case "artifact", "enchantment", "creature", "planeswalker", "land", "battle":
				ok = ok && isType(c, w)
			default:
				return false, false
			}
		}
		if ok {
			return true, true
		}
	}
	return false, true
}

// emptyEdictWaste is the price of the cast's player picks whose edict
// bullet finds nothing to take, for the caller to subtract.
func (p *Policy) emptyEdictWaste(st *state, card *protocol.CardView, cp castParams, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) float64 {
	if !p.cfg.EmptyEdictBullets || card == nil || card.Modes == nil || len(cp.Modes) == 0 {
		return 0
	}
	var waste float64
	for _, t := range targets {
		if t.Kind != "player" || t.ID == st.me || !plainPick(entryOf(t)) {
			continue
		}
		if t.Mode < 0 || t.Mode >= len(cp.Modes) {
			continue
		}
		opt := cp.Modes[t.Mode]
		if opt < 0 || opt >= len(card.Modes.Options) {
			continue
		}
		m := edictBulletRe.FindStringSubmatch(strings.TrimSpace(card.Modes.Options[opt].Label))
		if m == nil {
			continue
		}
		kind := strings.ToLower(strings.TrimSpace(m[1]))
		if _, ok := edictKindMatches(kind, &protocol.CardView{}); !ok {
			continue
		}
		found, understood := false, true
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller != t.ID {
				continue
			}
			match, ok := edictKindMatches(kind, c)
			if !ok {
				understood = false
				break
			}
			if match {
				found = true
				break
			}
		}
		if found || !understood {
			continue
		}
		v, _ := p.pricedTargetsGross(st, []targetRef{t}, entryOf, card, card)
		waste += v
	}
	return waste
}
