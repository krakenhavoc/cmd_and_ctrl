package heuristic

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// aura_grant.go is #7072's Config.CounterPricesAuraGrant: a counter at
// an opponent's Aura spell is priced by what the Aura gives the creature
// it enchants, not by the Aura's own body.
//
// In 3-seat 56308 A (round 5) Battle Mastery was on the stack, aimed at
// a 6/4 flying Aurelia about to attack, and the bot held a free Fierce
// Guardianship. counter_threat.go priced the Aura as an unattached
// permanent (about 2.10), below KeepCounterThreat, so the bot passed and
// Aurelia hit for 12.
//
// The grant is read from the Aura's static rows, the labels the catalog
// writes for them ("Attached creature has double strike.", "Attached
// creature gets +2/+0."; "enchanted" is read the same). It counts only
// when the enchanted creature is an opponent's that can attack and, with
// the grant, no creature of the bot's (tapped or not) could block it: a
// creature that cannot reach the bot is another seat's problem, and the
// counter is kept. Its price is the extra damage one hit deals the bot
// (double strike hits twice; evasion makes the whole hit new), at
// Weights.Power a point, the scale a creature's power is priced on, plus
// LethalClockFloor when that hit becomes lethal: by life, or as a
// commander's damage (CR 903.10a).

var auraGrantRe = regexp.MustCompile(`(?i)^(?:attached|enchanted|equipped) creature (?:gets ([+-]\d+)/[+-]\d+(?: and has ([^.]+))?|has ([^.]+))\.?$`)

// auraGranted is host with the grants of Aura c's static rows applied,
// and whether c declares any.
func auraGranted(c, host *protocol.CardView) (*protocol.CardView, bool) {
	out := *host
	out.Abilities = slices.Clone(host.Abilities)
	found := false
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "static" {
			continue
		}
		m := auraGrantRe.FindStringSubmatch(strings.TrimSpace(r.Label))
		if m == nil {
			continue
		}
		found = true
		if m[1] != "" {
			n, _ := strconv.Atoi(m[1])
			out.Power += n
		}
		kws := m[2] + m[3]
		for _, kw := range strings.FieldsFunc(strings.ReplaceAll(kws, " and ", ","), func(r rune) bool { return r == ',' }) {
			if kw = strings.ToLower(strings.TrimSpace(kw)); kw != "" && !hasKeyword(&out, kw) {
				out.Abilities = append(out.Abilities, kw)
			}
		}
	}
	return &out, found
}

// hitDamage is one unblocked hit of creature a: its combat power, twice
// with double strike.
func hitDamage(a *protocol.CardView) int {
	d := max(combatPower(a), 0)
	if hasKeyword(a, "double strike") {
		d *= 2
	}
	return d
}

// auraGrantThreat is what the Aura spell c on the stack (item) adds to
// the bot's danger through its host, before leaderBoost. Zero with the
// config off, for an Aura with no grant read, a host that is the bot's,
// and one the bot can block.
func (st *state) auraGrantThreat(cfg Config, c *protocol.CardView, item *protocol.StackItemView) float64 {
	if !cfg.CounterPricesAuraGrant || c == nil || item == nil || !strings.Contains(c.TypeLine, "Aura") || st.seat == nil {
		return 0
	}
	var host *protocol.CardView
	for _, ref := range item.Targets {
		if h := st.bf[ref.ID]; ref.Kind == "card" && h != nil && isCreature(h) {
			host = h
			break
		}
	}
	if host == nil || host.Controller == st.me || hasKeyword(host, "defender") || hasRestriction(host, "cant_attack") {
		return 0
	}
	granted, ok := auraGranted(c, host)
	if !ok || st.canBlockAlready(granted) {
		return 0
	}
	before := 0
	if !st.canBlockAlready(host) {
		before = hitDamage(host)
	}
	after := hitDamage(granted)
	if after <= before {
		return 0
	}
	v := st.w.Power * float64(after-before)
	lethal := st.seat.Life > 0 && after >= st.seat.Life && before < st.seat.Life
	if host.IsCommander {
		limit := 21
		if s := st.view.Settings; s != nil && s.CommanderDamage > 0 {
			limit = s.CommanderDamage
		}
		have := st.seat.CommanderDamage[host.InstanceID]
		lethal = lethal || (have+after >= limit && have+before < limit)
	}
	if lethal {
		v += cfg.LethalClockFloor
	}
	return v
}
