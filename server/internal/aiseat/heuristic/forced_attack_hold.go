package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// forced_attack_hold.go is #7164's Config.HoldForcedAttackMana: the mana
// of a row that makes the opponents' creatures attack (Bident of
// Thassa's "{1}{U}, {T}: Creatures your opponents control attack this
// turn if able") is a hold for HoldUpMana (holdup.go).
//
// PriceForcedAttacks (forced_attack.go) prices the row before an
// opponent's attack and the answer window stops the seat there, but only
// mana the bot's own turn happened to leave paid for it (6 uses in 48
// logged games): holdCards read the hand alone, so nothing weighed the
// row against what that turn spent the mana on.
//
// With the switch on, an untapped permanent of the bot's with such a row,
// read from its declared purpose, is a reactive hold card: its mana, what
// the forced attack will be worth, and forcedAttackChance. The value is
// that of the first opponent in turn order, before the bot untaps, whose
// forced attack clears InstantThreshold, because that is the window that
// takes it. For one opponent it is:
//
//   - each creature that has to attack and has no vigilance, at
//     forced_attack.go's tap share: it cannot block on the bot's turn,
//     nor any other opponent's until its controller untaps. A creature
//     tapped on the bot's turn attacked (or was used) without being made
//     to, so it earns nothing, though it still counts as an attacker;
//   - plus what the bot's untapped creatures kill of them without dying,
//     less the life the unblocked ones cost the bot. A loss counts at the
//     chance the attack comes at the bot (forcedAttackShare). A gain
//     counts only heads-up: the attackers' controller picks whom each one
//     attacks (CR 508.1b), and with another player to attack it would not
//     pick the bot's blockers.
//
// An opponent with nothing that can attack is no hold, nor is one whose
// attackers could kill the bot or cost it more than they give. The second
// and third terms are read in the opponent's window as well, so the hold
// is not kept for an attack the bot then declines to force.
//
// The rest is holdUp's: a line that leaves the mana is kept, and a line
// worth more than the hold spends it.

// forcedAttackChance is the chance a forced attack the bot keeps mana for
// is still worth forcing when its window comes: the opponent may lose the
// creatures or cast blockers of its own to stay behind first.
const forcedAttackChance = 0.75

// chanceKinds are the hold kinds cast only at their chance, as opposed
// to holdSure.
var chanceKinds = []holdKind{holdCounter, holdShield, holdForced}

// forcedAttackRow is c's activated row that forces the opponents' attack
// and costs mana and a tap at most, or nil.
func forcedAttackRow(c *protocol.CardView) *protocol.ActivatedAbilityView {
	for i := range c.ActivatedAbilities {
		r := &c.ActivatedAbilities[i]
		if r.Purpose == nil || !r.Purpose.ForcesOpponentsAttack || r.ManaCost == "" ||
			r.SorcerySpeed || r.ConditionUnmet || r.OnceUsed || r.CantActivate != "" ||
			r.SacrificeSelf || r.LifeCost > 0 {
			continue
		}
		return r
	}
	return nil
}

// forcedAttackHolds are the bot's permanents whose forced attack is worth
// keeping mana for, as hold cards.
func (p *Policy) forcedAttackHolds(st *state) []holdCard {
	if !p.cfg.HoldForcedAttackMana || !p.cfg.PriceForcedAttacks {
		return nil
	}
	var out []holdCard
	value, read := 0.0, false
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me {
			continue
		}
		row := forcedAttackRow(c)
		if row == nil || row.TapCost && (c.Tapped || isCreature(c) && c.ActivationSick()) {
			continue
		}
		if !read {
			value, read = p.forcedAttackAhead(st), true
		}
		if value <= 0 {
			return nil
		}
		mana := row.ManaCost
		if row.ChargedManaCost != nil {
			mana = *row.ChargedManaCost
		}
		cost := parseManaCost(mana, 0)
		if cost.total() == 0 {
			continue
		}
		out = append(out, holdCard{card: c, cost: cost, kind: holdForced, value: value, chance: forcedAttackChance})
	}
	return out
}

// forcedAttackAhead is what the row is worth before the bot next untaps:
// the first opponent's forced attack, in turn order, that the bot would
// take. 0 with none.
func (p *Policy) forcedAttackAhead(st *state) float64 {
	seats := st.view.Seats
	n := len(seats)
	as := st.view.Turn.ActiveSeat
	if !st.myTurn && as >= 0 && as < n {
		switch st.step {
		case "upkeep", "draw", "precombat_main", "begin_combat":
			if v := p.forcedAttackAt(st, seats[as].ID); v > p.cfg.InstantThreshold {
				return v
			}
		}
	}
	next := st.turnAfter()
	if next < 0 {
		return 0
	}
	for k := range n {
		id := seats[(next+k)%n].ID
		if st.oursIsTurnOf(id) { // #9576 (shared_turn_next.go)
			return 0
		}
		if seats[(next+k)%n].Eliminated {
			continue
		}
		if v := p.forcedAttackAt(st, id); v > p.cfg.InstantThreshold {
			return v
		}
	}
	return 0
}

// forcedAttackAt is what forcing opponent seat's attack on its next turn
// is worth, read from the board as it is.
func (p *Policy) forcedAttackAt(st *state, seat string) float64 {
	var attackers []*protocol.CardView
	var v float64
	power := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != seat || !isCreature(c) || hasKeyword(c, "defender") || hasRestriction(c, "cant_attack") ||
			c.Tapped && WontUntap(c) {
			continue
		}
		attackers = append(attackers, c)
		power += max(c.Power, 0)
		if c.Tapped || hasKeyword(c, "vigilance") {
			continue
		}
		// By its controller's next turn it is no longer sick (CR 302.6).
		ready := *c
		ready.SummoningSick = false
		v += tapAttackShare * st.w.CreatureValue(&ready) * p.cfg.RemovalConfidence
	}
	if me := st.evals[st.me]; len(attackers) == 0 || me != nil && !me.CantLoseLife && power >= me.Life {
		return 0
	}
	return v + p.forcedAttackAtMe(st, seat, attackers)
}

// forcedAttackAtMe is what opponent seat's attackers do to the bot when
// they are made to attack: the ones its untapped creatures kill without
// dying, less the life the unblocked ones take, at the chance they come
// at the bot.
func (p *Policy) forcedAttackAtMe(st *state, seat string, attackers []*protocol.CardView) float64 {
	home := homeBlockers(st)
	byWorth := append([]*protocol.CardView(nil), attackers...)
	sort.SliceStable(byWorth, func(i, j int) bool { return st.w.CombatValue(byWorth[i]) > st.w.CombatValue(byWorth[j]) })
	used := map[string]bool{}
	var v float64
	for _, a := range byWorth {
		if hasKeyword(a, "menace") {
			continue
		}
		for _, b := range home {
			if !used[b.InstanceID] && couldBlock(st, st.me, a, b) && kills(b, a) && !blockerDies(a, b) {
				used[b.InstanceID] = true
				v += p.cfg.RemovalConfidence * st.w.CombatValue(a)
				break
			}
		}
	}
	if me := st.evals[st.me]; me != nil && !me.CantLoseLife {
		hit := 0
		for _, a := range crackUnblocked(st, attackers, home, func(c *protocol.CardView) float64 { return float64(combatPower(c)) }) {
			hit += combatDamage(a)
		}
		v -= st.w.lifeLossCost(me.Life, float64(hit))
	}
	share, only := p.forcedAttackShare(st, seat, len(home))
	if v > 0 && !only {
		// The attack goes where it does better.
		return 0
	}
	return v * share
}

// forcedAttackShare is the chance opponent seat's forced attackers come
// at the bot: certain heads-up, or while every other player they could
// attack has more untapped creatures than the bot's `home`; else an even
// share of the players. only is true when there is nobody else to attack.
func (p *Policy) forcedAttackShare(st *state, seat string, home int) (share float64, only bool) {
	others, softest := 0, true
	for _, o := range st.opps {
		if o == nil || o.Eliminated || o.ID == seat {
			continue
		}
		others++
		if o.UntappedCreatures <= home {
			softest = false
		}
	}
	if softest {
		return 1, others == 0
	}
	return 1 / float64(others+1), false
}

// forcedAttackExchange is forcedAttackAtMe in the active opponent's own
// window (forced_attack.go), under the switch.
func (p *Policy) forcedAttackExchange(st *state, seat string, attackers []*protocol.CardView) float64 {
	if !p.cfg.HoldForcedAttackMana {
		return 0
	}
	return p.forcedAttackAtMe(st, seat, attackers)
}

// keepForcedAttackMana reserves the held row's mana when a cast is paid
// (keep_mana.go), after every held instant and before the next spell in
// hand, so the cast a hold still makes leaves the row's colour.
func (p *Policy) keepForcedAttackMana(st *state, k *manaKeep) {
	if k == nil {
		return
	}
	var rows []keepHeld
	for _, h := range p.forcedAttackHolds(st) {
		rows = append(rows, keepHeld{id: h.card.InstanceID, cost: h.cost, instant: true})
	}
	if len(rows) == 0 {
		return
	}
	at := sort.Search(len(k.held), func(i int) bool { return !k.held[i].instant })
	k.held = append(k.held[:at:at], append(rows, k.held[at:]...)...)
}
