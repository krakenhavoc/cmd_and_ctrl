package heuristic

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fight_chain.go is Config.PriceFightChains (#6763): a fight with an
// opposing creature is also worth what the damage and the deaths set off.
//
// fightValue counted who dies, so a fight that only wakes the bot's own
// Ripjaw Raptor ("Enrage: draw a card") was worth nothing, one that kills
// an opponent's was a clean kill, and Apex Altisaur, whose enrage fights
// again, took the biggest kill first though a victim that hits it back
// starts the next fight.
//
// With the switch on, for each of the two creatures:
//
//   - its enrage rows pay when the other deals it damage, lethal or not,
//     and its dies rows (AbilityRowView.Dies) when that damage kills it;
//   - a row is read from its declared purpose, else its label: cards,
//     life, lands, tokens, +1/+1 counters if it lives, damage reflected ("that
//     much") or fixed. Its controller gets it, through giftsValue. An
//     opponent's reflected damage is taken to come at the bot. A row that
//     says none of these is Config.DeathPayoff, or nothing when it reads
//     as a drawback;
//   - an opposing victim's declared tokens and drains stay with
//     victim_dies.go and kill_drains.go, which already charge them;
//   - "Enrage: it fights" on the bot's creature, if it lives, adds the
//     best next fight with the damage it has taken, up to
//     fightChainDepth of them. An opponent's kills the bot's best
//     creature its power can.
//
// The wire has no flag for an enrage row, so it is told by its label:
// the ability word, "is dealt damage", or "it deals that much damage to
// …" on a creature (Brash Taunter, Boros Reckoner).

// fightChainDepth bounds how many further fights an "Enrage: it fights"
// is followed for.
const fightChainDepth = 3

var (
	selfDamageRow  = regexp.MustCompile(`^(?:enrage\b|whenever (?:this creature|it) is dealt damage\b|(?:it|he|she) deals that much damage to (?:any (?:other )?target|target (?:opponent|player)|the chosen player|each player|you)\b)`)
	reflectsDamage = regexp.MustCompile(`\bdeals that much damage to (.+)$`)
	drawsThatMany  = regexp.MustCompile(`\bdraws? that many cards\b`)
	gainsLife      = regexp.MustCompile(`\bgains? (\d+) life\b`)
	fixedDamage    = regexp.MustCompile(`\b(\d+) damage to (target creature|target opponent|target player|any target|each opponent)\b`)
	labelToken     = regexp.MustCompile(`\bcreates? (?:up to )?(an?|one|two|three|\d+) (\d+)/(\d+)\b`)
	selfCounters   = regexp.MustCompile(`\b(an?|one|two|three|\d+) \+1/\+1 counters? on (?:it|him|her|this creature)\b`)
	rowDrawback    = regexp.MustCompile(`\b(?:lose|remove|discard)\b|(?:^|[:,] ?)(?:you )?sacrifice\b|\bdamage to you\b`)
)

func labelNumber(s string) int {
	switch s {
	case "a", "an", "one":
		return 1
	case "two":
		return 2
	case "three":
		return 3
	}
	n, _ := strconv.Atoi(s)
	return n
}

// fightDamage is what a deals b in a fight.
func fightDamage(a, b *protocol.CardView) int {
	if protectedFrom(b, a) {
		return 0
	}
	return max(a.Power, 0)
}

// fightChain is what the bot's src fighting opposing creature c sets off
// beyond the deaths fightValue counts. fought is the opposing creatures
// already fought in this chain, and depth the fights it may still add.
func (p *Policy) fightChain(st *state, src, c *protocol.CardView, fought map[string]bool, depth int) float64 {
	gifts := map[string]*giftAmounts{}
	var v float64
	refight := false
	took := fightDamage(c, src)
	srcDies := damageKills(c, src, took)
	for _, r := range firedRows(src, took, srcDies) {
		if !r.Dies && strings.Contains(strings.ToLower(r.Label), "fight") {
			refight = !srcDies
			continue
		}
		v += p.payFightRow(st, gifts, src, r, took, srcDies, fought)
	}
	dealt := fightDamage(src, c)
	cDies := damageKills(src, c, dealt)
	for _, r := range firedRows(c, dealt, cDies) {
		if !r.Dies && strings.Contains(strings.ToLower(r.Label), "fight") {
			if !cDies {
				v -= st.bestOwnLoss(c, max(c.Power, 0), src, srcDies)
			}
			continue
		}
		v += p.payFightRow(st, gifts, c, r, dealt, cDies, fought)
	}
	v += p.giftsValue(st, gifts, nil)
	if refight && depth > 0 {
		hurt := *src
		hurt.DamageMarked += took
		var next *protocol.CardView
		best := 0.0
		// In battlefield order, so that a tie is the same every time.
		for i := range st.view.Battlefield.Cards {
			o := st.bf[st.view.Battlefield.Cards[i].InstanceID]
			if o == nil || o.Controller == st.me || !isCreature(o) || fought[o.InstanceID] || cantBeTargeted(o) || protectedFrom(o, src) {
				continue
			}
			if fv := p.fightExchange(st, &hurt, targetRef{Kind: "card", ID: o.InstanceID}, o); fv > best {
				next, best = o, fv
			}
		}
		if next != nil {
			fought[next.InstanceID] = true
			// The chain is a "may" ("up to one"): never less than none.
			v += max(best+p.fightChain(st, &hurt, next, fought, depth-1), 0)
		}
	}
	return v
}

// cantBeTargeted reports an opposing creature the bot cannot target.
func cantBeTargeted(c *protocol.CardView) bool {
	return hasKeyword(c, "hexproof") || hasKeyword(c, "shroud")
}

// firedRows is c's triggered rows that a fight dealing it dmg fires: its
// enrage rows, and its dies rows when it dies.
func firedRows(c *protocol.CardView, dmg int, dies bool) []*protocol.AbilityRowView {
	if c.Unimplemented {
		return nil
	}
	var out []*protocol.AbilityRowView
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" {
			continue
		}
		selfDies := r.Dies || r.Purpose != nil && r.Purpose.Fires == "self_dies"
		if selfDies && dies || !selfDies && dmg > 0 && selfDamageRow.MatchString(strings.ToLower(strings.TrimSpace(r.Label))) {
			out = append(out, r)
		}
	}
	return out
}

// payFightRow adds what one firing of c's row r does to gifts, and
// returns what it is worth to the bot outside them (a creature it kills).
// dmg is the damage c was dealt.
func (p *Policy) payFightRow(st *state, gifts map[string]*giftAmounts, c *protocol.CardView, r *protocol.AbilityRowView, dmg int, dies bool, fought map[string]bool) float64 {
	give := func(seat string) *giftAmounts {
		if gifts[seat] == nil {
			gifts[seat] = &giftAmounts{}
		}
		return gifts[seat]
	}
	label := strings.ToLower(r.Label)
	mine := c.Controller == st.me
	pp := r.Purpose
	if pp == nil {
		pp = &protocol.PurposeView{}
	}
	g := give(c.Controller)
	read := false
	switch m := diesDrawRe.FindStringSubmatch(label); {
	case pp.Draws > 0:
		g.draws, read = g.draws+pp.Draws, true
	case drawsThatMany.MatchString(label):
		g.draws, read = g.draws+dmg, true
	case m != nil:
		g.draws, read = g.draws+labelNumber(m[1]), true
	}
	if m := gainsLife.FindStringSubmatch(label); pp.LifeGain > 0 {
		g.lifeGain, read = g.lifeGain+pp.LifeGain, true
	} else if m != nil {
		g.lifeGain, read = g.lifeGain+labelNumber(m[1]), true
	}
	if lands := pp.Lands; lands > 0 || strings.Contains(label, "land card, onto the battlefield") {
		// Ranging Raptors.
		g.strength, read = g.strength+st.w.ManaSource*float64(max(lands, 1)), true
	}
	if !mine && (pp.Fires == "self_dies" || pp.DeathPayoff) {
		// Its tokens and drains are victim_dies.go's and kill_drains.go's.
		return 0
	}
	if tv := st.countedTokensValue(c, pp); tv > 0 {
		g.strength, read = g.strength+tv, true
	} else if m := labelToken.FindStringSubmatch(label); m != nil {
		body := protocol.CardView{Power: labelNumber(m[2]), Toughness: labelNumber(m[3]), IsToken: true, TypeLine: "Token Creature", Controller: c.Controller}
		g.strength, read = g.strength+float64(labelNumber(m[1]))*st.w.CreatureValue(&body), true
	}
	if m := selfCounters.FindStringSubmatch(label); m != nil {
		read = true
		if !dies && !c.CantHaveCounters {
			g.strength += float64(labelNumber(m[1])) * (st.w.Power + st.w.Toughness)
		}
	}
	each := pp.LoseLifeEachOpponent + pp.DamageEachOpponent
	aimed := 0
	if m := reflectsDamage.FindStringSubmatch(label); m != nil {
		read = true
		switch {
		case strings.HasPrefix(m[1], "you"):
			g.damage += dmg
		case strings.HasPrefix(m[1], "each player"):
			g.damage += dmg
			each += dmg
		default:
			aimed = dmg
		}
	}
	var v float64
	if m := fixedDamage.FindStringSubmatch(label); m != nil {
		n := labelNumber(m[1])
		read = true
		switch m[2] {
		case "target creature":
			if mine {
				v += p.bestOpposingKill(st, c, n, fought)
			} else {
				v -= st.bestOwnLoss(c, n, nil, false)
			}
		case "each opponent":
			if each == 0 {
				each = n
			}
		default:
			aimed = n
		}
	}
	if each > 0 {
		read = true
		for id, e := range st.evals {
			if id != c.Controller && e != nil && !e.Eliminated {
				give(id).damage += each
			}
		}
	}
	if aimed > 0 {
		if at := p.fightAim(st, c.Controller, aimed); at != "" {
			give(at).damage += aimed
		}
	}
	if !read && !rowDrawback.MatchString(label) {
		g.strength += p.cfg.DeathPayoff
	}
	return v
}

// fightAim is the seat a "that much damage to target opponent" of from's
// is taken to hit: the bot for an opponent's, and for the bot's own the
// seat the damage is worth the most at.
func (p *Policy) fightAim(st *state, from string, n int) string {
	if from != st.me {
		return st.me
	}
	at, best := "", 0.0
	for i := range st.view.Seats {
		id := st.view.Seats[i].ID
		if e := st.evals[id]; id == st.me || e == nil || e.Eliminated {
			continue
		}
		if v := p.giftsValue(st, map[string]*giftAmounts{id: {damage: n}}, nil); at == "" || v > best {
			at, best = id, v
		}
	}
	return at
}

// bestOpposingKill is the best opposing creature n damage from the bot's
// src kills, leaving out those already fought.
func (p *Policy) bestOpposingKill(st *state, src *protocol.CardView, n int, fought map[string]bool) float64 {
	best := 0.0
	for id, o := range st.bf {
		if o.Controller == st.me || !isCreature(o) || fought[id] || cantBeTargeted(o) || !damageKills(src, o, n) {
			continue
		}
		v, _ := p.damageCardValue(st, id, n, src)
		best = max(best, v)
	}
	return best
}

// bestOwnLoss is the bot's best creature n damage from opposing src
// kills. fighter, the bot's creature in the fight, is read with the
// damage src has already dealt it, and left out when it is gone.
func (st *state) bestOwnLoss(src *protocol.CardView, n int, fighter *protocol.CardView, gone bool) float64 {
	best := 0.0
	for id, o := range st.bf {
		if o.Controller != st.me || !isCreature(o) || cantBeTargeted(o) {
			continue
		}
		if fighter != nil && id == fighter.InstanceID {
			if gone {
				continue
			}
			hurt := *fighter
			hurt.DamageMarked += fightDamage(src, fighter)
			o = &hurt
		}
		if damageKills(src, o, n) {
			best = max(best, st.w.CreatureValue(o))
		}
	}
	return best
}
