package heuristic

import (
	"sort"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_animate.go is Config.PriceLandAnimation (#8351, #8352): a creature
// land's own "this land becomes a 2/2 creature until end of turn" row is
// priced by the fight the new creature makes, in place of the flat
// ActivateBase.
//
// The row declares only `animate` (and EmptyWithoutCombat, #7802), and
// names no target, so animate_attack.go (#6665), which prices a row that
// animates a target by the attack the animated permanent makes, never
// read it. At ActivateBase (+0.50) it was the turn's last mana sink
// (#4559): in bot143's 16 audit games the bot animated its creature
// lands 74 times in its own precombat main phase, and 45 of those lands
// never attacked or blocked that turn. Shambling Vent's {1}{W}{B} was
// paid three turns running at 40 life with no attack behind it, and the
// three lands stayed tapped through every opponent's turn. On an
// opponent's turn the same +0.50 is below InstantThreshold, so it was
// never animated to block: at 4 life against five attackers, with
// Mutavault and an Island untapped, the bot kept two blockers, took 5
// and died; a third blocker would have left it on 1 (seed 14300307,
// turn 11).
//
// With the switch on:
//
//   - In the bot's own precombat main phase and beginning of combat, the
//     row is worth the animated land's best attack this turn
//     (attackGivenUp, as crew_attack.go prices a crewed Vehicle). A land
//     that entered this turn without haste is summoning-sick (CR 302.6)
//     and worth nothing. A land that is the body the team's swing at an
//     opponent is short of a kill (landCompletesKill) is worth at least
//     LethalClockFloor.
//   - In an opponent's declare attackers step, it is worth
//     shieldLethalSave when the combat damage coming at the bot through
//     its untapped blockers kills it and the animated land as one more
//     blocker does not (attacker_save.go's credit for removal that stops
//     lethal damage, #7089).
//
// Only a land row that animatesItselfThisTurn (animate_self_paid.go,
// which also declines one that leaves a tapped creature) is read. The
// card in play sends no rules text and the row no size, so the size and
// keywords are read off the row's label: "becomes a 2/3 white and black
// Elemental creature with lifelink". A quoted granted ability is not
// read, and a label without a size keeps the old price.

// landAnimateKeywords are the keywords a creature land's label can grant
// that the combat reads look for.
var landAnimateKeywords = []string{
	"flying", "first strike", "double strike", "deathtouch", "lifelink", "trample",
	"menace", "vigilance", "reach", "hexproof", "haste", "infect",
}

// animatedLand is land src as its own animation row leaves it, read from
// the row's label, or nil when the label names no size.
func animatedLand(src *protocol.CardView, row *protocol.ActivatedAbilityView) *protocol.CardView {
	if src == nil || row == nil || !isLand(src) || isCreature(src) || !animatesItselfThisTurn(row) {
		return nil
	}
	l := strings.ToLower(row.Label)
	_, rest, ok := strings.Cut(l, " becomes a ")
	if !ok {
		return nil
	}
	pow, rest, ok := leadingInt(rest)
	if !ok || !strings.HasPrefix(rest, "/") {
		return nil
	}
	tough, rest, ok := leadingInt(rest[1:])
	if !ok {
		return nil
	}
	// The creature's own clause: up to a granted ability's quote or the
	// end of the sentence.
	if i := strings.IndexAny(rest, "\"."); i >= 0 {
		rest = rest[:i]
	}
	var kws []string
	if _, with, ok := strings.Cut(rest, " with "); ok {
		for _, kw := range landAnimateKeywords {
			if strings.Contains(with, kw) {
				kws = append(kws, kw)
			}
		}
	}
	return animatedAs(src, &protocol.PumpView{Power: pow, Toughness: tough, Keywords: kws})
}

// leadingInt reads the decimal number s starts with.
func leadingInt(s string) (int, string, bool) {
	n, i := 0, 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		n = n*10 + int(s[i]-'0')
		i++
	}
	return n, s[i:], i > 0
}

// landAnimateValue prices the bot's own creature land's animation row
// with the switch on. False when the Config, the row or the window does
// not price one, which keeps the row's other prices.
func (p *Policy) landAnimateValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, targets int) (float64, string, bool) {
	if !p.cfg.PriceLandAnimation || targets > 0 || src == nil || src.Controller != st.me || src.Tapped {
		return 0, "", false
	}
	animated := animatedLand(src, row)
	if animated == nil {
		return 0, "", false
	}
	switch {
	case st.myTurn && (st.step == "precombat_main" || st.step == "begin_combat"):
		if !hasKeyword(animated, "haste") && st.enteredThisTurn(src.InstanceID) {
			animated.SummoningSick = true
		}
		if !couldAttack(animated) {
			return 0, "activate (animate the land: it can't attack)", true
		}
		if p.landCompletesKill(st, animated, row) {
			return max(p.attackGivenUp(st, animated), p.cfg.LethalClockFloor), "activate (animate the land: it completes a lethal swing)", true
		}
		return p.attackGivenUp(st, animated), "activate (animate the land to attack)", true
	case !st.myTurn && st.step == "declare_attackers" && st.myEval != nil && !st.myEval.CantLoseLife:
		life := st.myEval.Life
		have := st.untappedBlockers()
		if landBlockThrough(st, have) >= life && landBlockThrough(st, append(have, animated)) < life {
			if p.heldShieldNeedsMana(st, row) {
				// #10200 (land_animate_shield.go): the held flash shield
				// prevents it all, after blocks.
				return 0, "activate (animate the land: its mana casts the held shield)", true
			}
			return shieldLethalSave, "activate (animate the land to block lethal damage)", true
		}
		return 0, "", false
	}
	return 0, "", false
}

// landCompletesKill reports whether the animated land, as one more
// attacker, turns the bot's swing at an opponent into a kill: the team's
// combat damage there (teamDamage, the lethal search's read) reaches the
// seat's life with the land and not without it. attackGivenUp prices the
// land alone, and a 2/2 into blockers is worth nothing by itself even
// when it is the body the kill is short of.
func (p *Policy) landCompletesKill(st *state, animated *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	spare := p.spareMana(st) - manaValue(row.ManaCost, 0)
	for _, o := range st.opps {
		if o == nil || o.Life <= 0 || o.CantLoseLife {
			continue
		}
		if p.teamDamage(st, o, nil, nil, []*protocol.CardView{animated}, nil, nil, false, nil, spare) >= o.Life &&
			p.teamDamage(st, o, nil, nil, nil, nil, nil, false, nil, spare) < o.Life {
			return true
		}
	}
	return false
}

// untappedBlockers are the bot's untapped creatures that can block.
func (st *state) untappedBlockers() []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		b := &st.view.Battlefield.Cards[i]
		if b.Controller == st.me && isCreature(b) && !b.Tapped && !hasRestriction(b, "cant_block") {
			out = append(out, b)
		}
	}
	return out
}

// landBlockThrough is the combat damage the attackers at the bot deal it
// when blockers each block one of them: the attackers by damage, most
// first, each blocked by the blocker able to block it that can block the
// fewest of the others. A blocked trampler connects for what its blocker
// does not absorb, and a menace attacker is left unblocked. It is a
// floor on what blocks can stop, not the block the bot will declare.
func landBlockThrough(st *state, blockers []*protocol.CardView) int {
	var atks []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		if a := &st.view.Battlefield.Cards[i]; st.atUs(a.AttackingTarget) && a.Controller != st.me {
			atks = append(atks, a)
		}
	}
	sort.SliceStable(atks, func(i, j int) bool { return combatDamage(atks[i]) > combatDamage(atks[j]) })
	used := make([]bool, len(blockers))
	dmg := 0
	for _, a := range atks {
		hit := combatDamage(a)
		pick, reach := -1, 0
		if !hasKeyword(a, "menace") {
			for i, b := range blockers {
				if used[i] || !couldBlock(st, st.me, a, b) {
					continue
				}
				n := 0
				for _, o := range atks {
					if couldBlock(st, st.me, o, b) {
						n++
					}
				}
				if pick < 0 || n < reach {
					pick, reach = i, n
				}
			}
		}
		if pick < 0 {
			dmg += hit
			continue
		}
		used[pick] = true
		if hasKeyword(a, "trample") {
			dmg += max(hit-effectiveToughness(blockers[pick]), 0)
		}
	}
	return dmg
}
