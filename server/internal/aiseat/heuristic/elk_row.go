package heuristic

import (
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// elk_row.go is Config.PriceElkRows (#10364, data190): an activated row
// of the bot's own that makes its pick lose all abilities for good and
// become a creature with a set base power and toughness (Oko, Thief of
// Crowns' +1: "Target artifact or creature loses all abilities and
// becomes a green Elk creature with base power and toughness 3/3") prices
// a pick of the bot's own permanent, or its teammate's, by the body it
// becomes against what the permanent is worth now.
//
// Such a row declares no purpose, so every pick of the bot's own was
// priced at the flat OwnPermanentTarget, the price of a pump. In the
// data190 round (seed 19060807, round 12, seq 2112) atraxa-superfriends
// priced the +1 at +1.30 at each of its own 7/7 flying, trampling Wurm
// tokens, over Oko's +2, and made one a vanilla Elk. The effect has no
// duration (CR 611.2a), and it removes the abilities and sets the base
// power and toughness (CR 613.4b), so counters still apply on top
// (CR 613.4c). With the switch the pick is worth the Elk body (the base
// stats plus its counters, no abilities) less the permanent's worth now:
// a 7/7 flier, a commander or a creature with useful rows is a loss below
// no pick, and a Food or an idle 1/1 made a 3/3 is a gain, scaled to a
// tiebreak under half of OwnPermanentTarget on top of it, as a copy's is
// (copyPickTie). An opponent's pick is priced as before.
//
// A row whose change lasts only "until end of turn" is left alone.

// elkRowBase reports the base power and toughness an activated row's
// pick becomes, when the row's text makes it lose all abilities for good
// and become a creature with them.
func elkRowBase(label string) (pow, tough int, ok bool) {
	l := strings.ToLower(label)
	if strings.Contains(l, "until end of turn") || strings.Contains(l, "until your next turn") {
		return 0, 0, false
	}
	const lose = "loses all abilities and "
	i := strings.Index(l, lose)
	if i < 0 || !(strings.HasPrefix(l[i+len(lose):], "becomes ") || strings.HasPrefix(l[i+len(lose):], "is ")) {
		return 0, 0, false
	}
	const base = "base power and toughness "
	j := strings.Index(l[i:], base)
	if j < 0 {
		return 0, 0, false
	}
	p, t, found := strings.Cut(l[i+j+len(base):], "/")
	if !found {
		return 0, 0, false
	}
	t, _, _ = strings.Cut(t, ".")
	t, _, _ = strings.Cut(t, " ")
	pow, perr := strconv.Atoi(p)
	tough, terr := strconv.Atoi(t)
	if perr != nil || terr != nil {
		return 0, 0, false
	}
	return pow, tough, true
}

// elkBody is the vanilla creature c becomes: the base stats, its
// counters on top, no abilities. Its controller, tapped and sick state,
// and its commander mark stay, so the two prices differ only by the body.
func elkBody(c *protocol.CardView, pow, tough int) protocol.CardView {
	b := protocol.CardView{
		InstanceID: c.InstanceID, Name: c.Name, Owner: c.Owner, Controller: c.Controller,
		IsToken: c.IsToken, IsCommander: c.IsCommander, KnownByYou: true,
		TypeLine: "Creature — Elk", Power: pow, Toughness: tough,
		Tapped: c.Tapped, SummoningSick: c.SummoningSick, Counters: c.Counters,
	}
	b.Power += c.Counters["+1/+1"] - c.Counters["-1/-1"]
	b.Toughness += c.Counters["+1/+1"] - c.Counters["-1/-1"]
	b.Power = max(b.Power, 0)
	return b
}

// splitElkPicks takes the picks of the bot's own team's permanents out
// of the row's targets and prices each by the Elk body it becomes less
// what it is worth now. Every other pick is kept for the ordinary price.
func (p *Policy) splitElkPicks(st *state, row *protocol.ActivatedAbilityView, targets []targetRef) (rest []targetRef, v float64) {
	if !p.cfg.PriceElkRows || row == nil {
		return targets, 0
	}
	pow, tough, ok := elkRowBase(row.Label)
	if !ok {
		return targets, 0
	}
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil || !(st.countsAsMine(c) || st.mateCard(c)) {
			rest = append(rest, t)
			continue
		}
		body := elkBody(c, pow, tough)
		gain := -st.permanentValue(c)
		if body.Toughness > 0 {
			gain += st.w.CreatureValue(&body)
		}
		if gain > 0 {
			v += p.cfg.OwnPermanentTarget + copyPickTie(p.cfg, gain)
			continue
		}
		v += gain
	}
	return rest, v
}
