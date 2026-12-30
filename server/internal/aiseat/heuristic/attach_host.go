package heuristic

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attach_host.go — #7205: which of the bot's creatures an Equipment or
// a buff Aura goes on, priced by what it adds to each.
//
// The first equip of an unattached Equipment was priced flat
// (ActivateBase plus OwnPermanentTarget) whatever creature it pointed
// at, so every host tied and the bot took the first one listed, which
// TargetOrder sorts by board value, biggest first. In the aggro2 round's
// 72 games all 115 first equips with a choice went to that creature:
// Lightning Greaves on a Lyra that could already attack over Adeline
// cast this turn (seed 210104), Loxodon Warhammer on a summoning-sick
// Lyra over a hasty Aurelia (210102). A buff Aura is priced at a share
// of its host's worth (aura_host.go), so Rancor went on a sick 9/9 over
// a commander that could swing (210310).
//
// With Config.PriceAttachHosts the grant is read off the attachment's
// static rows ("Equipped creature gets +2/+0 and has trample.",
// "Equipped creature has haste and shroud.") and priced on each host it
// may go on (attachHostGain):
//
//   - this turn's attack, the pump's gain on it (pumpAttackGain), which
//     is nothing after combat, nothing on a creature that cannot attack
//     unless the grant brings haste, and the whole attack of a
//     summoning-sick creature when it does;
//   - the lasting body: CombatValue with the grant less without, a
//     keyword the host already has counting for nothing, haste counting
//     only in this turn's attack, a second hit of double strike counted
//     at the host's power, added power credited at half on a host
//     without evasion (blockers stop it) and a quarter more on the
//     commander (commander damage);
//   - for a first shroud, hexproof, indestructible or protection on the
//     host, attachProtectShare of the host's worth (permanentValue, the
//     worth TargetOrder sorts by), attachCommanderProtectShare on the
//     bot's own commander, so a shield still goes on the creature most
//     worth keeping.
//
// A move of an attachment between two of the bot's own creatures keeps
// equip_move.go's rule, with one thing added: a grant that brings the new
// host nothing it does not have (attachAddsNothing) is no reason to move.
//
// An equip's price is its old flat price less what the best host would
// gain over this one: the best host keeps exactly what equipping cost
// before, so whether to equip at all is unchanged, and the worse hosts
// rank below it. A buff Aura is ranked the same way, by gain alone: its
// cast at the best host keeps the price aura_host.go gave that host, and
// the others are charged the gain they fall short by, so a bigger body
// no longer wins by its size. An attachment whose rows the regexp does
// not read (Lion Sash's "for each", Skullclamp's draw) keeps its old
// price.
//
// attachProtectShare is the share of its host's worth a first
// shield (shroud, hexproof, indestructible, protection) is priced at.
const attachProtectShare = 0.15

// attachCommanderProtectShare is that share on the bot's own commander.
// Removed, it costs {2} more each time it is cast again (CR 903.8) and its
// deck is built around it, so the shield is worth more there, as #7283
// found for the shield a haste Equipment's move takes off it. At the flat
// share Swiftfoot Boots went on a 1/1 Thelonite Hermit cast that turn, for
// one damage, over Kaust, Eyes of the Glade (judged-19ca84f3-546-s0). Two
// windows bound it: above 0.165 Kaust gets the Boots, and below 0.25
// Lightning Greaves still give Malakir Bloodwitch's 4 in the air its haste
// over a hasty Edgar Markov (seed 210302).
const attachCommanderProtectShare = 0.20

// attachGroundShare is the part of the power an attachment adds that a
// host without evasion is not credited with: blockers stop it.
const attachGroundShare = 0.5

// attachCommanderShare is the extra credit for power on the bot's
// commander, whose damage also counts toward commander damage.
const attachCommanderShare = 0.25

var (
	attachPumpRe = regexp.MustCompile(`(?i)^(?:attached|enchanted|equipped) creature gets ([+-]\d+)/([+-]\d+)(?: and has ([^.]+))?\.?$`)
	attachHasRe  = regexp.MustCompile(`(?i)^(?:attached|enchanted|equipped) creature has ([^.]+)\.?$`)
	attachUnblRe = regexp.MustCompile(`(?i)^(?:attached|enchanted|equipped) creature can't be blocked\.?$`)
)

// attachGrant is the grant an Equipment's or Aura's static rows declare:
// power, toughness, keywords and "can't be blocked". Protection is kept
// apart, as the colours or quality after "protection from".
type attachGrant struct {
	pump       protocol.PumpView
	protection []string
	// triggers are the rows that fire on the host's combat (#7669,
	// attach_host_triggers.go); set by hostGrant only.
	triggers []hostTrigger
}

// readAttachGrant is readAttachRows for a buff: false also for a grant that
// lowers toughness (Skullclamp's +1/-1), whose equip is priced by its draws
// (#7146).
func readAttachGrant(c *protocol.CardView) (attachGrant, bool) {
	g, ok := readAttachRows(c)
	if g.pump.Toughness < 0 {
		return attachGrant{}, false
	}
	return g, ok
}

// readAttachRows reads c's static rows. False when no row reads.
func readAttachRows(c *protocol.CardView) (attachGrant, bool) {
	var g attachGrant
	found := false
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "static" {
			continue
		}
		label := strings.TrimSpace(r.Label)
		kws := ""
		switch m := attachPumpRe.FindStringSubmatch(label); {
		case m != nil:
			p, _ := strconv.Atoi(m[1])
			t, _ := strconv.Atoi(m[2])
			g.pump.Power += p
			g.pump.Toughness += t
			kws = m[3]
		case attachHasRe.MatchString(label):
			kws = attachHasRe.FindStringSubmatch(label)[1]
		case attachUnblRe.MatchString(label):
			g.pump.CantBeBlocked = true
			found = true
			continue
		default:
			continue
		}
		found = true
		for _, kw := range strings.FieldsFunc(strings.ReplaceAll(kws, " and ", ","), func(r rune) bool { return r == ',' }) {
			kw = strings.ToLower(strings.TrimSpace(kw))
			switch {
			case kw == "":
			case strings.HasPrefix(kw, "protection from "):
				g.protection = append(g.protection, strings.TrimPrefix(kw, "protection from "))
			default:
				g.pump.Keywords = append(g.pump.Keywords, kw)
			}
		}
	}
	return g, found
}

// newOn is g less what host already has: its keywords and its
// protections, and "can't be blocked" when it already can't be. Shroud over
// hexproof, or hexproof over shroud, is a shield it has.
func (g attachGrant) newOn(host *protocol.CardView) attachGrant {
	out := attachGrant{pump: protocol.PumpView{Power: g.pump.Power, Toughness: g.pump.Toughness}}
	warded := hasKeyword(host, "shroud") || hasKeyword(host, "hexproof")
	for _, kw := range g.pump.Keywords {
		if !hasKeyword(host, kw) && !(warded && (kw == "shroud" || kw == "hexproof")) {
			out.pump.Keywords = append(out.pump.Keywords, kw)
		}
	}
	out.pump.CantBeBlocked = g.pump.CantBeBlocked && !slices.Contains(host.Restrictions, "cant_be_blocked")
	for _, q := range g.protection {
		if !hasProtectionFrom(host, q) {
			out.protection = append(out.protection, q)
		}
	}
	return out
}

// hasProtectionFrom reports whether c has protection from q (a colour
// word or a quality, "red", "creatures").
func hasProtectionFrom(c *protocol.CardView, q string) bool {
	for _, p := range c.Protection {
		if strings.EqualFold(p.Value, q) || strings.EqualFold(p.Printed, q) || strings.EqualFold(colorWords[p.Value], q) {
			return true
		}
	}
	return false
}

// with is host with g applied: the body attachHostGain compares.
func (g attachGrant) with(host *protocol.CardView) *protocol.CardView {
	up := pumped(host, []*protocol.PurposeView{{Pump: &g.pump}})
	if g.pump.CantBeBlocked {
		up.Restrictions = append(slices.Clone(host.Restrictions), "cant_be_blocked")
	}
	for _, q := range g.protection {
		up.Protection = append(slices.Clone(up.Protection), protocol.ProtectionView{Kind: "quality", Value: q, Printed: q})
	}
	return up
}

// shields reports whether g, less what host has (newOn), gives host a
// first shroud, hexproof, indestructible or protection.
func (g attachGrant) shields(host *protocol.CardView) bool {
	if len(g.protection) > 0 && len(host.Protection) == 0 {
		return true
	}
	for _, kw := range g.pump.Keywords {
		switch kw {
		case "shroud", "hexproof", "indestructible":
			return true
		}
	}
	return false
}

// attachHostGain is what grant g adds to the bot's creature host: this
// turn's attack, the lasting body and a first shield. g is the whole
// grant; what host already has is taken off first.
func (p *Policy) attachHostGain(st *state, g attachGrant, host *protocol.CardView) float64 {
	n := g.newOn(host)
	now, _ := p.pumpAttackGain(st, host, &n.pump)
	// #7833: a host that stops being a creature when this turn ends
	// keeps the attachment for this turn's attack only.
	if p.cfg.AttachHostsLastTheTurn && host.CreatureThisTurnOnly {
		return max(now, 0)
	}
	return max(now, 0) + st.lastingOn(p.cfg, host, st.attachLastingGain(n, host)) + p.hostTriggerGain(st, g, host)
}

// attachStaysWithHost is the part of attachHostGain that is not the body
// the grant adds for good: this turn's attack and the host's triggers.
func (p *Policy) attachStaysWithHost(st *state, g attachGrant, host *protocol.CardView) float64 {
	n := g.newOn(host)
	now, _ := p.pumpAttackGain(st, host, &n.pump)
	if p.cfg.AttachHostsLastTheTurn && host.CreatureThisTurnOnly {
		return max(now, 0)
	}
	return max(now, 0) + p.hostTriggerGain(st, g, host)
}

// attachLastingGain is attachHostGain without this turn's attack or g's triggers: what
// grant n, already less what host has (newOn), adds to host for good.
func (st *state) attachLastingGain(n attachGrant, host *protocol.CardView) float64 {
	// Haste is worth only the attack it makes now: on a creature that
	// can already attack it adds nothing that lasts.
	keep := n
	keep.pump.Keywords = slices.DeleteFunc(slices.Clone(n.pump.Keywords), func(kw string) bool { return kw == "haste" })
	up := keep.with(host)
	lasting := st.w.CombatValue(up) - st.w.CombatValue(host)
	dP := combatPower(up) - combatPower(host)
	// A second hit: double strike, new or already there, doubles what
	// the power deals.
	lasting += st.w.Power * float64(hitDamage(up)-hitDamage(host)-dP)
	// Power on a creature ordinary blockers stop reaches a player less
	// often than power that flies over them, and a commander's counts
	// toward commander damage too (CR 903.10a).
	if !evasive(up) {
		lasting -= attachGroundShare * st.w.Power * float64(dP)
	}
	if host.IsCommander {
		lasting += attachCommanderShare * st.w.Power * float64(dP)
	}
	if n.shields(host) {
		share := attachProtectShare
		if host.IsCommander && host.Owner == st.me {
			share = attachCommanderProtectShare
		}
		lasting += share * st.permanentValue(host)
	}
	return lasting
}

// attachHostShortfall is how much less grant g adds to host than to the
// best of hosts, zero for the best. host must be one of hosts.
func (p *Policy) attachHostShortfall(st *state, g attachGrant, host *protocol.CardView, hosts []*protocol.CardView) float64 {
	mine := p.attachHostGain(st, g, host)
	best := mine
	for _, o := range hosts {
		if o.InstanceID == host.InstanceID {
			continue
		}
		best = max(best, p.attachHostGain(st, g, o))
	}
	return best - mine
}

// ownHosts is the bot's creatures among the ids, or, with none listed,
// every creature of the bot's that its own abilities can target (shroud
// stops them, CR 702.18a), less skip.
func (st *state) ownHosts(ids []string, skip string) []*protocol.CardView {
	var out []*protocol.CardView
	add := func(c *protocol.CardView) {
		if c != nil && c.InstanceID != skip && c.Controller == st.me && isCreature(c) {
			out = append(out, c)
		}
	}
	if len(ids) > 0 {
		for _, id := range ids {
			add(st.bf[id])
		}
		return out
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if !hasKeyword(c, "shroud") {
			add(c)
		}
	}
	return out
}

// firstEquipShortfall is Config.PriceAttachHosts' charge on an equip of
// src onto one of the bot's creatures when src is on none of them: what
// the best host would gain over this one. False when the Config, the
// row or the grant does not apply, which keeps the flat price.
func (p *Policy) firstEquipShortfall(st *state, src *protocol.CardView, cp activateParams) (float64, bool) {
	if !p.cfg.PriceAttachHosts || src == nil || src.Controller != st.me {
		return 0, false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !row.Equip {
		return 0, false
	}
	if h := st.attach.hostOf(src); h != nil && h.Controller == st.me && isCreature(h) {
		return 0, false
	}
	target := equipTarget(st, cp)
	if target == nil || target.Controller != st.me {
		return 0, false
	}
	g, ok := p.hostGrant(st, src)
	if !ok {
		return 0, false
	}
	var ids []string
	if row.LegalTargets != nil {
		ids = row.LegalTargets.Cards
	}
	hosts := st.ownHosts(ids, src.InstanceID)
	if !slices.ContainsFunc(hosts, func(c *protocol.CardView) bool { return c.InstanceID == target.InstanceID }) {
		hosts = append(hosts, target)
	}
	if p.cfg.AttachRestOnce {
		// perf8: the host table once a state (attach_rest_memo.go).
		if p.cfg.FirstEquipAtRest {
			if short, ok := p.attachRestShortfallOnce(st, src, row, g, target, hosts); ok {
				return short, true
			}
		}
		return p.attachHostShortfallOnce(st, src, row, g, target, hosts), true
	}
	if p.cfg.FirstEquipAtRest {
		if short, ok := p.attachRestShortfall(st, src, row, g, target, hosts); ok {
			return short, true
		}
	}
	return p.attachHostShortfall(st, g, target, hosts), true
}

// attachRestMargin and attachRestPerMana price the second equip a first
// equip onto a host the move rule would take the Equipment off again costs:
// the margin, so a host it stays on wins a tie, and a share per mana of the
// equip cost. Sword of Feast and Famine's {2} is 0.50, above the 0.32 by
// which a Monk outranked Loyal Warhound (seed 7863004, turn 8), and far
// below a kill this turn's attack makes.
const (
	attachRestMargin  = 0.1
	attachRestPerMana = 0.2
)

// attachRestShortfall is Config.FirstEquipAtRest's charge on a first equip
// of src onto target (#7864). The first equip ranked hosts by what the
// grant adds (attachHostGain) and the #2449 move rule by the hosts'
// bodies, so when the two disagreed the bot equipped one creature and paid
// the equip again in the next window: Sword of Fire and Ice onto Inspiring
// Overseer, then onto Aurelia (seed 7862000, turn 6). Here a host the move
// rule would not leave the Equipment on (equipRestsOn) has the second
// equip taken off its gain, and the shortfall is measured against the best
// host so priced. False when no host is a rest point, which keeps
// attachHostShortfall's price.
func (p *Policy) attachRestShortfall(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, g attachGrant, target *protocol.CardView, hosts []*protocol.CardView) (float64, bool) {
	defer st.sharePushes()()
	net := func(h *protocol.CardView) (float64, bool) {
		v, _, ok := p.attachRestNet(st, src, row, g, h, hosts)
		return v, ok
	}
	best, rests := 0.0, false
	for i, h := range hosts {
		v, ok := net(h)
		if i == 0 || v > best {
			best = v
		}
		rests = rests || ok
	}
	if !rests {
		return 0, false
	}
	mine, _ := net(target)
	return max(best-mine, 0), true
}

// attachRestNet is attachRestShortfall's price of host h: what the grant
// adds there, less the second equip when the move rule would take it off
// again; also attachHostGain's gain on h, and whether h is a rest point.
func (p *Policy) attachRestNet(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, g attachGrant, h *protocol.CardView, hosts []*protocol.CardView) (net, raw float64, rests bool) {
	again := attachRestMargin + attachRestPerMana*float64(manaValue(row.ManaCost, 0))
	gain := p.attachHostGain(st, g, h)
	raw = gain
	if st.equipRestsOn(p.cfg, src, g, h, hosts) {
		return gain, raw, true
	}
	// #9313: the body it adds goes on to the creature the move takes it
	// to, so it is worth no more than it is there; this turn's attack
	// and the host's triggers stay with h, as the move rule's trigger
	// hold keeps them (Config.FirstEquipCountsTheMove).
	if p.cfg.FirstEquipCountsTheMove {
		if to := st.equipMovesTo(p.cfg, src, g, h, hosts); to != nil {
			keep := p.attachStaysWithHost(st, g, h)
			gain = keep + min(gain-keep, p.attachHostGain(st, g, to)-p.attachStaysWithHost(st, g, to))
		}
	}
	return gain - again, raw, false
}

// equipTarget is the creature an equip move points at.
func equipTarget(st *state, cp activateParams) *protocol.CardView {
	for _, t := range cp.Targets {
		if t.Kind == "player" {
			continue
		}
		return st.bf[t.ID]
	}
	return nil
}

// attachAddsNothing reports whether an equip that moves src off one of the
// bot's creatures brings its target nothing: every keyword src grants the
// target has already, and src grants no power, toughness or protection. A
// second hexproof or shroud counts as had: Lightning Greaves on a creature
// in Swiftfoot Boots (judged-7293f785-2945-s1) adds only a shroud over the
// hexproof, which stops the bot's own spells too (CR 702.18a). False when
// the Config, the row or the grant does not apply.
func (p *Policy) attachAddsNothing(st *state, src *protocol.CardView, cp activateParams) bool {
	if !p.cfg.PriceAttachHosts || src == nil || src.Controller != st.me {
		return false
	}
	row := rowAt(src, cp.AbilityIndex)
	host := st.attach.hostOf(src)
	if row == nil || !row.Equip || host == nil || host.Controller != st.me || !isCreature(host) {
		return false
	}
	target := equipTarget(st, cp)
	if target == nil || target.Controller != st.me {
		return false
	}
	g, ok := readAttachGrant(src)
	if !ok || g.pump.Power != 0 || g.pump.Toughness != 0 {
		return false
	}
	// A row the grant does not read (an attack trigger, "for each") may
	// be what the move is for.
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind == "triggered" || r.Kind == "static" && !attachRowReads(r.Label) {
			return false
		}
	}
	n := g.newOn(target)
	return len(n.protection) == 0 && !n.pump.CantBeBlocked && len(n.pump.Keywords) == 0
}

// attachRowReads reports whether readAttachGrant reads a static label.
func attachRowReads(label string) bool {
	label = strings.TrimSpace(label)
	return attachPumpRe.MatchString(label) || attachHasRe.MatchString(label) || attachUnblRe.MatchString(label)
}

// buffAuraShortfall is Config.PriceAttachHosts' charge on a buff Aura
// cast at the bot's creature t. aura_host.go prices the cast at a share
// of t's worth, which puts the Aura on the biggest body, sick or not; with
// the grant read, the host is ranked by what the grant adds instead. The
// charge moves t's price to the price the best host (by that gain) had,
// less what that host would gain over t: the best host keeps its old
// price, and size no longer ranks the others. False when it does not
// apply.
func (p *Policy) buffAuraShortfall(st *state, card *protocol.CardView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceAttachHosts || card == nil || auraPurposeOf(card) != auraBenefit || len(targets) != 1 || targets[0].Kind != "card" {
		return 0, false
	}
	target := st.bf[targets[0].ID]
	if target == nil || target.Controller != st.me || !isCreature(target) {
		return 0, false
	}
	g, ok := readAttachGrant(card)
	if !ok {
		return 0, false
	}
	var ids []string
	if card.LegalTargets != nil {
		ids = card.LegalTargets.Cards
	}
	hosts := st.ownHosts(ids, "")
	best, bestGain := target, p.attachHostGain(st, g, target)
	mine := bestGain
	for _, o := range hosts {
		if o.InstanceID == target.InstanceID {
			continue
		}
		if og := p.attachHostGain(st, g, o); og > bestGain {
			best, bestGain = o, og
		}
	}
	if best == target {
		return 0, true
	}
	worth := func(c *protocol.CardView) float64 {
		v, _ := st.auraHostPrice(p.cfg, auraBenefit, targetRef{Kind: "card", ID: c.InstanceID})
		return v
	}
	return (bestGain - mine) + worth(target) - worth(best), true
}
