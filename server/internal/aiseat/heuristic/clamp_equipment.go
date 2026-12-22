package heuristic

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clamp_equipment.go is Config.ClampKeepsEquipment (#7243): the creature a
// clamp kills is charged without what its own Equipment grants it.
//
// clampDrawValue prices Skullclamp's equip onto a creature it kills as the
// cards drawn less sacrificeLoss of the creature, and that loss is the
// creature's whole board value. An Equipment does not die with its
// creature: it stays on the battlefield, unattached (score.go's
// isEquipment), and its grant goes with it to the next host. So Swiftfoot
// Boots' "hexproof and haste" on a Birds of Paradise is not lost when the
// clamp kills the Birds, yet it added 2.10 to the loss and priced the
// equip at −2.15 (data26, wide 53111 A, turn 11: two cards for a Birds on
// a board of 25 lands, passed).
//
// The rule reads the wire: each Equipment attached to the creature, and its
// static rows "Attached (or Equipped) creature gets +N/+M[ and has …]" or
// "… has …". The creature is priced with that power and toughness taken
// off and those keywords removed. A keyword the creature also has on its
// own is removed too: the view does not say which source gave it, and the
// error is a small undercharge on a rare board. An Aura is left in the
// price: unlike an Equipment it does not survive its creature, so its
// grant is lost.
//
// A keyword granted until end of turn (Localized Destruction's
// indestructible) is the other half of #7243. The view does not mark it,
// so it is still charged.
//
// Off, as the arena's `heuristic-clampequipped`, the loss is the whole
// creature, as before.

var (
	equipGetsRe  = regexp.MustCompile(`(?i)^(?:attached|equipped) creature gets ([+-]\d+)/([+-]\d+)(?: and has ([^.]+))?\.?$`)
	equipHasRe   = regexp.MustCompile(`(?i)^(?:attached|equipped) creature has ([^.]+)\.?$`)
	keywordSepRe = regexp.MustCompile(`\s*(?:,\s*and\s+|,\s*|\s+and\s+)`)
)

// equipGrant is what one Equipment's static rows give the creature it is
// attached to: a power and toughness change and keywords (lowercase).
type equipGrant struct {
	power, toughness int
	keywords         []string
}

// readEquipGrant reads an Equipment's static grant rows. ok is false when
// no row is one this file reads.
func readEquipGrant(e *protocol.CardView) (equipGrant, bool) {
	var g equipGrant
	ok := false
	for _, r := range e.AbilityRows {
		if r.Kind != "static" {
			continue
		}
		l := strings.TrimSpace(r.Label)
		if m := equipGetsRe.FindStringSubmatch(l); m != nil {
			p, _ := strconv.Atoi(m[1])
			t, _ := strconv.Atoi(m[2])
			g.power += p
			g.toughness += t
			g.keywords = append(g.keywords, splitKeywords(m[3])...)
			ok = true
			continue
		}
		if m := equipHasRe.FindStringSubmatch(l); m != nil {
			g.keywords = append(g.keywords, splitKeywords(m[1])...)
			ok = true
		}
	}
	return g, ok
}

// splitKeywords splits "hexproof and haste" or "flying, vigilance, and
// lifelink" into lowercase keywords.
func splitKeywords(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	var out []string
	for _, k := range keywordSepRe.Split(s, -1) {
		if k = strings.ToLower(strings.TrimSpace(k)); k != "" {
			out = append(out, k)
		}
	}
	return out
}

// withoutEquipmentGrants is c as it would be with the Equipment attached
// to it taken off: c itself when nothing attached grants it anything.
func (st *state) withoutEquipmentGrants(c *protocol.CardView) *protocol.CardView {
	if c == nil {
		return nil
	}
	var total equipGrant
	found := false
	for _, e := range st.bf {
		if !isEquipment(e) || e.AttachedTo == nil || e.AttachedTo.Kind == "player" || e.AttachedTo.ID != c.InstanceID {
			continue
		}
		g, ok := readEquipGrant(e)
		if !ok {
			continue
		}
		found = true
		total.power += g.power
		total.toughness += g.toughness
		total.keywords = append(total.keywords, g.keywords...)
	}
	if !found {
		return c
	}
	bare := *c
	bare.Power -= total.power
	bare.Toughness -= total.toughness
	if len(total.keywords) > 0 && len(c.Abilities) > 0 {
		drop := make(map[string]bool, len(total.keywords))
		for _, k := range total.keywords {
			drop[k] = true
		}
		bare.Abilities = nil
		for _, a := range c.Abilities {
			if !drop[strings.ToLower(strings.TrimSpace(a))] {
				bare.Abilities = append(bare.Abilities, a)
			}
		}
	}
	return &bare
}

// clampLoss is what the bot gives up when a clamp kills c: sacrificeLoss
// of c, without its own Equipment's grants under ClampKeepsEquipment.
func (p *Policy) clampLoss(st *state, c *protocol.CardView) float64 {
	if p.cfg.ClampKeepsEquipment {
		c = st.withoutEquipmentGrants(c)
	}
	return st.sacrificeLoss(p.cfg, c)
}
