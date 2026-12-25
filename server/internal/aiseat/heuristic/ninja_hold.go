package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ninja_hold.go is Config.HoldNinjas (#6879): a Ninja in hand is not cast
// in the bot's first main phase when this turn's combat can put it onto
// the battlefield by ninjutsu (CR 702.49a) for less.
//
// ninjutsu.go (#6808) prices the swap in the declare-blockers step, but
// a Ninja cast in the first main phase is no longer in hand by then. In
// 24 all-heuristic games of wide table E, every Ninja in dimir-ninjas was
// cast in its main phase in one to four games and ninjutsu'd at most
// once: Ninja of the Deep Hours was cast in 3 games and ninjutsu'd once.
//
// Cast precombat, the Ninja is summoning sick and cannot attack this
// turn. Kept in hand, it can come in through an unblocked attacker in
// the declare-blockers step, attacking, for its ninjutsu cost, and its
// "deals combat damage to a player" trigger fires this turn. If no
// attacker gets through, the second main phase can still cast it, so
// the hold loses nothing but the mana another precombat cast would have
// used. So, in the bot's own turn before combat, the cast of a Ninja is
// held (it is no candidate and no plan member) when:
//
//   - the card has a ninjutsu row whose mana value is below the card's,
//     and the bot has the mana for that row now;
//   - the bot controls a creature that can attack this turn (untapped,
//     not summoning sick or with haste, no defender) that some opponent
//     has no untapped creature able to block (couldBlock: flying,
//     "can't be blocked", shadow, landwalk, or an empty board).
//
// With Config.HoldNinjasPastBlockers (#7352) the attacker also gets
// through when each of that opponent's untapped creatures able to block
// it would die blocking it alone without killing it: no block profits
// the defender. judged34 (seed 841209, turn 19): dimir-ninjas hard-cast
// Ingenious Infiltrator for {2}{U}{B} beside Yuriko, Solemn Simulacrum
// and Ink-Eyes, where its ninjutsu {U}{B} off an unblocked attacker would
// have returned Solemn for its enter trigger again, fired the hit, and
// left {1}{U} for Sakashima's Student or Negate.
//
// The second main phase is not held: the attack is over, and the next
// one is a turn away.

// ninjutsuRow returns the card's ninjutsu zone row, nil when it has none.
func ninjutsuRow(card *protocol.CardView) *protocol.ActivatedAbilityView {
	if card == nil {
		return nil
	}
	for i := range card.ZoneAbilities {
		if strings.Contains(strings.ToLower(card.ZoneAbilities[i].Label), "ninjutsu") {
			return &card.ZoneAbilities[i]
		}
	}
	return nil
}

// holdsNinja reports whether m casts a Ninja the bot keeps in hand for
// this turn's ninjutsu (see the file comment), or, with
// Config.NinjutsuKeepsMana, another cast that spends the mana that
// ninjutsu needs (spendsNinjutsuMana).
func (p *Policy) holdsNinja(st *state, m legal.Move) bool {
	return p.holdsNinjaCast(st, m) || p.spendsNinjutsuMana(st, m)
}

// holdsNinjaCast reports whether m casts a Ninja the bot keeps in hand
// for this turn's ninjutsu.
func (p *Policy) holdsNinjaCast(st *state, m legal.Move) bool {
	if !p.cfg.HoldNinjas || !st.myTurn || !st.sorcerySpeed || !attackAhead(st.step) || m.Kind != legal.KindCast {
		return false
	}
	cp := decode[castParams](m.Params)
	if cp.FromZone != "" && cp.FromZone != "hand" {
		return false
	}
	card := st.castSource(cp.InstanceID)
	row := ninjutsuRow(card)
	if row == nil || !isCreature(card) || row.ManaCost == "" {
		return false
	}
	if manaValue(row.ManaCost, 0) >= manaValue(card.ManaCost, 0) {
		return false
	}
	cost := parseManaCost(row.ManaCost, 0)
	if _, ok := payMana(st.manaAvailable(p.manaModel(st)), cost, nil); !ok {
		return false
	}
	return st.unblockedAttackerAhead(p.cfg.HoldNinjasPastBlockers)
}

// unblockedAttackerAhead reports whether the bot controls a creature that
// can attack this turn and that some live opponent has no untapped
// creature able to block, or, with pastBlockers, none that profits from
// blocking it (noProfitableBlockFor).
func (st *state) unblockedAttackerAhead(pastBlockers bool) bool {
	if st.view == nil {
		return false
	}
	cards := st.view.Battlefield.Cards
	for i := range cards {
		a := &cards[i]
		if a.Controller != st.me || !isCreature(a) || a.Tapped || hasKeyword(a, "defender") ||
			hasRestriction(a, "cant_attack") || (a.SummoningSick && !hasKeyword(a, "haste")) {
			continue
		}
		for _, o := range st.opps {
			if o.Eliminated {
				continue
			}
			if st.noBlockerFor(o.ID, a) || pastBlockers && st.noProfitableBlockFor(o.ID, a) {
				return true
			}
		}
	}
	return false
}

// noProfitableBlockFor reports whether every untapped creature of seat
// `defender` that could block atk would die blocking it alone and leave
// it alive (#7352): the defender gains nothing by blocking.
func (st *state) noProfitableBlockFor(defender string, atk *protocol.CardView) bool {
	cards := st.view.Battlefield.Cards
	for i := range cards {
		b := &cards[i]
		if b.Controller != defender || !isCreature(b) || b.Tapped || !couldBlock(st, defender, atk, b) {
			continue
		}
		if blockerKills, attackerKills := st.soloExchange(atk, b, true); blockerKills || !attackerKills {
			return false
		}
	}
	return true
}

// noBlockerFor reports whether seat `defender` has no untapped creature
// that could block atk.
func (st *state) noBlockerFor(defender string, atk *protocol.CardView) bool {
	cards := st.view.Battlefield.Cards
	for i := range cards {
		b := &cards[i]
		if b.Controller != defender || !isCreature(b) || b.Tapped {
			continue
		}
		if couldBlock(st, defender, atk, b) {
			return false
		}
	}
	return true
}

// spendsNinjutsuMana is #8146's Config.NinjutsuKeepsMana. HoldNinjas
// keeps the Ninja in hand for the declare-blockers step, but not the
// mana its ninjutsu needs there: any other precombat cast could take
// the turn below the ninjutsu cost. judged75 (`judged-62e97aa1-903-s2`,
// seed 7575106, round 6): with six mana, an unblocked Thieving Skydiver
// and Orochi Soul-Reaver (ninjutsu {3}{B}) in hand, the bot cast
// Forger's Foundry and Slither Blade, which left two. The Skydiver hit
// alone, and the next round it did the same beside Arvinox.
//
// So, in the window where the Ninja's own cast is held, another cast
// waits for after combat when the mana left once it is paid, plus what
// a mana rock it casts makes (an artifact taps the turn it enters, CR
// 302.6 binds creatures only), no longer pays the cheapest held Ninja's
// ninjutsu. If no attacker gets through, the second main phase still
// offers the cast with the same mana. A creature with haste is not held:
// it could attack this turn. Neither is a cast the bot can't pay now.
func (p *Policy) spendsNinjutsuMana(st *state, m legal.Move) bool {
	if !p.cfg.NinjutsuKeepsMana || !p.cfg.HoldNinjas || !st.myTurn || !st.sorcerySpeed || !attackAhead(st.step) ||
		m.Kind != legal.KindCast || st.seat == nil {
		return false
	}
	cp := decode[castParams](m.Params)
	card := st.castSource(cp.InstanceID)
	if card == nil || isLand(card) || ninjutsuRow(card) != nil || isCreature(card) && hasKeyword(card, "haste") {
		return false
	}
	need, ok := p.heldNinjutsuCost(st)
	if !ok {
		return false
	}
	cost, ok := st.planCastCost(m, card, cp)
	if !ok {
		return false
	}
	mm := p.manaModel(st)
	rest, ok := payMana(st.manaAvailable(mm), cost, nil)
	if !ok {
		return false
	}
	if isArtifact(card) && !isCreature(card) {
		if src, ok := manaSourceOf(card, mm); ok && src.input == 0 {
			rest = append(rest, src.units...)
		}
	}
	_, ok = payMana(rest, need, nil)
	return !ok
}

// heldNinjutsuCost is the cheapest ninjutsu cost among the Ninjas in
// hand whose cast holdsNinjaCast holds now, and whether there is one.
func (p *Policy) heldNinjutsuCost(st *state) (manaCost, bool) {
	var best manaCost
	found := false
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		row := ninjutsuRow(c)
		if row == nil || !isCreature(c) || row.ManaCost == "" || manaValue(row.ManaCost, 0) >= manaValue(c.ManaCost, 0) {
			continue
		}
		cost := parseManaCost(row.ManaCost, 0)
		if _, ok := payMana(st.manaAvailable(p.manaModel(st)), cost, nil); !ok {
			continue
		}
		if !found || cost.total() < best.total() {
			best, found = cost, true
		}
	}
	if !found || !st.unblockedAttackerAhead(p.cfg.HoldNinjasPastBlockers) {
		return manaCost{}, false
	}
	return best, true
}

// activationSpendsNinjaHold is #8190's Config.NinjaHoldKeepsActivations.
// spendsNinjutsuMana holds the other casts that would spend a held
// Ninja's ninjutsu mana, but an activation was never held: with every
// cast set aside, the window's take was the best activation, and a mana
// sink came once nothing else cleared its bar. data90's seed 9090102,
// round 9: at 10 life, with Gonti in the command zone and Diluvian
// Primordial, Fallen Shinobi and Orochi Soul-Reaver in hand, the bot
// equipped Winged Boots (+0.90) and animated Cactus Preserve twice
// (+0.50). It then declined to attack, and had one mana left for its
// second main phase. In 8 such seat-turns of data90's 24 games, 6 ended
// with neither the ninjutsu nor the held casts.
//
// So, in the window where holdsNinja held a cast (held is the best one,
// priced heldVal), an activation i that costs mana waits when what it
// leaves no longer pays the cheapest held ninjutsu, or no longer pays the
// held cast and that cast is worth more than v. The second main phase
// holds nothing, so the activation is offered there with what is left.
func (p *Policy) activationSpendsNinjaHold(st *state, moves []legal.Move, i int, v float64, held int, heldVal float64) bool {
	if !p.cfg.NinjaHoldKeepsActivations || i < 0 || held < 0 || i >= len(moves) || moves[i].Kind != legal.KindActivate {
		return false
	}
	cost, ok := p.moveCost(st, moves[i])
	if !ok || cost.total() == 0 {
		return false
	}
	base := st.manaAvailable(p.manaModel(st))
	if need, ok := p.heldNinjutsuCost(st); ok && costLeavesHeld(base, cost, need) {
		return true
	}
	hc, ok := p.heldCastOf(st, moves, held, heldVal)
	return ok && heldVal > v && costLeavesHeld(base, cost, hc.cost)
}
