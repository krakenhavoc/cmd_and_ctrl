package heuristic

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_targets.go is #6896's Config.PriceUnpaidWard: the bot's own
// trigger aimed at an opponent's permanent with ward it cannot pay does
// nothing. Ward's trigger counters the ability unless its controller
// pays the cost (CR 702.21a), so with every land tapped Nelly Borca's
// suspect at Watcher of Hours (ward {3}) is countered, while Morska, with
// no ward, was on offer. Such a pick is priced as no pick at all, as
// destroy_targets.go prices a destroy at an indestructible permanent.
//
// The cost is read from the permanent's "Ward {N}" row or "ward {N}"
// keyword: mana against the bot's untapped sources and pool, "Pay N
// life" against its life (paying down to 0 loses), "Discard a card"
// against its hand. A cost the reader does not know is taken as payable,
// as before.

var wardLifeRe = regexp.MustCompile(`pay (\d+) life`)

// wardCost is the ward cost text of c, lower case, and whether c has
// ward at all.
func wardCost(c *protocol.CardView) (string, bool) {
	if c == nil {
		return "", false
	}
	for _, a := range c.Abilities {
		l := strings.ToLower(strings.TrimSpace(a))
		if strings.HasPrefix(l, "ward") {
			return strings.TrimSpace(strings.TrimLeft(strings.TrimPrefix(l, "ward"), "—-: ")), true
		}
	}
	for i := range c.AbilityRows {
		l := strings.ToLower(strings.TrimSpace(c.AbilityRows[i].Label))
		if c.AbilityRows[i].Kind == "triggered" && strings.HasPrefix(l, "ward") {
			return strings.TrimSpace(strings.TrimLeft(strings.TrimPrefix(l, "ward"), "—-: ")), true
		}
	}
	return "", false
}

// wardUnpayable reports a permanent of an opponent's whose ward the bot
// cannot pay now.
func (st *state) wardUnpayable(c *protocol.CardView) bool {
	if c == nil || c.Controller == st.me || st.seat == nil {
		return false
	}
	cost, ok := wardCost(c)
	if !ok || cost == "" {
		return false
	}
	if m := wardLifeRe.FindStringSubmatch(cost); m != nil {
		n, _ := strconv.Atoi(m[1])
		return st.myEval == nil || st.myEval.Life <= n
	}
	if strings.Contains(cost, "discard") {
		return len(st.seat.Hand.Cards) == 0
	}
	if strings.HasPrefix(cost, "{") {
		mc := parseManaCost(cost, 0)
		have := st.myMana + protocol.ManaPoolTotal(st.seat.ManaPool)
		return mc.total() > have
	}
	return false
}

// dropUnpaidWard drops the picks of opposing permanents whose ward the
// bot cannot pay.
func (st *state) dropUnpaidWard(targets []targetRef) []targetRef {
	var out []targetRef
	for _, t := range targets {
		if t.Kind != "player" && st.wardUnpayable(st.bf[t.ID]) {
			continue
		}
		out = append(out, t)
	}
	return out
}

// A suspect or goad (Nelly Borca, #6896) neither kills its pick nor
// lasts only a turn: a goaded creature must attack someone other than
// the bot until the bot's next turn (CR 701.15b), and a suspected one
// has menace and can't block for as long as it stays suspected (CR
// 701.60c). The removal price discounted a tapped creature and a
// commander (which "comes back"), so Morska, Undersea Sleuth, a tapped
// 4/5 commander, ranked under a summoning-sick 1/3. Such a pick is
// priced by the creature's whole body: untapped, as it will be when it
// attacks.

// goadsPick reports wording that suspects or goads its pick.
func goadsPick(text string) bool {
	return strings.Contains(text, "goad") || strings.Contains(text, "suspect")
}

// goadTargetsValue prices the picks of a suspect or goad. Its own
// creature is priced as before.
func (st *state) goadTargetsValue(cfg Config, targets []targetRef) float64 {
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil || !isCreature(c) || c.Controller == st.me {
			v += st.targetsValue(cfg, []targetRef{t})
			continue
		}
		body := *c
		body.Tapped, body.SummoningSick = false, false
		v += st.w.CreatureValue(&body)
	}
	return v
}

// pickText is the wording a pick_target prompt carries about what its
// trigger does: its reason and its shared target key (which names the
// row), or without a key the label of its source's only targeting
// triggered row. Lower case.
func (st *state) pickText(ch *protocol.PendingChoiceView) string {
	if ch == nil {
		return ""
	}
	parts := []string{ch.Reason, ch.SharedTargetKey}
	if src := st.bf[ch.Source]; src != nil && ch.SharedTargetKey == "" {
		var only string
		n := 0
		for i := range src.AbilityRows {
			r := &src.AbilityRows[i]
			if r.Kind == "triggered" && strings.Contains(strings.ToLower(r.Label), "target") {
				only = r.Label
				n++
			}
		}
		if n == 1 {
			parts = append(parts, only)
		}
	}
	return strings.ToLower(strings.Join(parts, " "))
}
