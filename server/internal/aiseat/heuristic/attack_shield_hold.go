package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_shield_hold.go is Config.AttackKeepsShield (#8197): in an
// opponent's declare attackers step, with creatures attacking the bot, a
// cast or an activation that would leave a fog in hand uncastable waits
// for the blockers step, unless what it targets is in this combat or it is
// worth more now than the fog's save against the attack as declared.
//
// shield_save.go prices a fog's save only once blockers are declared
// (combatDamageComing), so in the declare attackers step the fog was "a
// shield with nothing to save" and anything else with mana took it. On
// bot115's seed 11500207 round 10 the group-hug seat, holding 3 mana for
// Arachnogenesis for three rounds, cast Generous Gift at a summoning-sick
// Salvation Colossus that wasn't attacking, and took 26 with the fog in
// hand. takeSpendsHeld (#7084) guards only held removal, and
// sinkSpendsReserve (#7083) a shield only against a mana sink.
//
// The fog's save is read from the attackers as they stand: no blockers
// are declared yet, so it is every attacker's combat damage at the bot,
// priced as combatDamageSave and half_life_fog.go price it once blockers
// are declared. A take aimed at a permanent outside the combat loses
// only its chance to be cast before the bot's next turn, so it is weighed
// at holdRemovalShare of its price, as held removal's mana is (holdup.go).
// A fog whose save is under InstantThreshold is not cast in the blockers
// step either, so it keeps nothing. A take that targets an attacking
// creature, or that is itself a fog, is never held back. But held_pick.go's
// atBestPick doesn't move such a take off the attacker onto the card's
// best pick outside the combat while it would strand the fog: that is
// what the seed did, Gift at the attacking Hideous Taskmaster (+5.58)
// moved to the Colossus (+13.47), whose pick stays held for a later
// window.
//
// The seed's attackers show 9 damage, not the 26 they dealt: the
// Colossus's +2/+2 was on the stack, and Sawhorn Nemesis doubled the
// damage to its chosen player. #8217 (damage_doubler.go) reads the
// doubling, so the seed's attack reads 18, half of the bot's 35, and the
// Gift waits. With Config.ReadsStackAttackPumps (stack_attack_pump.go)
// the Colossus's pump on the stack is read too, and the attack reads 26.
//
// Off (BaselineConfig and the arena's `heuristic-without:AttackKeepsShield`)
// the fog's mana is spent as before.

// attackShieldSave is what a fog that prevents combat damage saves against
// the attack declared at the bot, before blockers: shieldLethalSave when it
// would kill the bot, halfLifeSave for a half-life fog against at least
// half its life, else the life at Weights.Life a point.
func (p *Policy) attackShieldSave(st *state, card *protocol.CardView) float64 {
	if st.myEval == nil {
		return 0
	}
	cmdrLethal := 21
	if s := st.view.Settings; s != nil && s.CommanderDamage > 0 {
		cmdrLethal = s.CommanderDamage
	}
	dmg, lethal := 0, false
	// #8217 (damage_doubler.go): a Sawhorn Nemesis that chose the bot.
	twice := st.damageToMeFactor()
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if !st.atUs(a.AttackingTarget) {
			continue
		}
		d := combatDamage(p.stackPumped(st, a)) * twice
		if d <= 0 {
			continue
		}
		dmg += d
		if a.IsCommander && st.seat != nil && st.seat.CommanderDamage[a.InstanceID]+d >= cmdrLethal {
			lethal = true
		}
	}
	if dmg <= 0 {
		return 0
	}
	if lethal || (!st.myEval.CantLoseLife && dmg >= st.myEval.Life) {
		return shieldLethalSave
	}
	v := st.w.Life * float64(dmg)
	if p.halfLifeFog(card, castParams{}) && st.costsHalfLife(dmg) {
		v = max(v, halfLifeSave)
	}
	return v
}

// attackedAtMe reports an opponent's declare attackers step with a
// creature attacking the bot itself.
func (st *state) attackedAtMe() bool {
	if st.myTurn || st.step != "declare_attackers" {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		if st.atUs(st.view.Battlefield.Cards[i].AttackingTarget) {
			return true
		}
	}
	return false
}

// moveTargetsCombat reports whether m targets a creature that is attacking.
func (st *state) moveTargetsCombat(m legal.Move) bool {
	for _, t := range decode[struct {
		Targets []targetRef `json:"targets"`
	}](m.Params).Targets {
		if c := st.bf[t.ID]; t.Kind == "card" && c != nil && c.AttackingTarget != "" {
			return true
		}
	}
	return false
}

// strandedShieldSave is the most a fog the bot can cast now saves against
// the attack declared at it, less its card, among those paying for
// moves[take] would leave uncastable. Zero when none is, or when the move
// is itself a fog.
func (p *Policy) strandedShieldSave(st *state, moves []legal.Move, take int) float64 {
	if !p.cfg.AttackKeepsShield || !p.cfg.PriceShieldSaves || take < 0 || take >= len(moves) {
		return 0
	}
	// #10413 (attack_ahead_keep.go): or before the active player's
	// attack, when it reaches the bot's life.
	ahead := !st.attackedAtMe() && p.lethalAttackAhead(st)
	if !ahead && !st.attackedAtMe() {
		return 0
	}
	m := moves[take]
	if m.Kind == legal.KindCast {
		cp := decode[castParams](m.Params)
		if c := st.castCard(cp); c != nil && (p.shieldSpell(c, cp) || p.keptAttackShield(c, cp)) {
			return 0
		}
	}
	cost, ok := p.moveCost(st, m)
	if !ok || cost.total() == 0 {
		return 0
	}
	base := st.manaAvailable(p.manaModel(st))
	best := 0.0
	for j := range moves {
		if j == take || moves[j].Kind != legal.KindCast {
			continue
		}
		cp := decode[castParams](moves[j].Params)
		card := st.castCard(cp)
		if card == nil || cp.InstanceID == castID(m) || !p.keptAttackShield(card, cp) {
			continue
		}
		hc, ok := p.heldCastOf(st, moves, j, 0)
		if !ok || !costLeavesHeld(base, cost, hc.cost) {
			continue
		}
		save := p.attackShieldSave(st, card)
		if ahead {
			save = shieldLethalSave
		}
		best = max(best, save-st.w.Hand)
	}
	// The fog is cast in the blockers step only over InstantThreshold: a
	// smaller save keeps nothing.
	if best <= p.cfg.InstantThreshold {
		return 0
	}
	return best
}

// takeStrandsShield reports whether moves[take], priced takeVal, would
// leave a fog the bot can cast now uncastable while the attack it saves
// from is declared at the bot and worth more.
func (p *Policy) takeStrandsShield(st *state, moves []legal.Move, take int, takeVal float64) bool {
	if take < 0 || take >= len(moves) {
		return false
	}
	// #10383 (shield_lethal_take.go): a take at an attacker that leaves the
	// attack lethal is held like any other.
	if st.moveTargetsCombat(moves[take]) && !p.takeLeavesLethal(st, moves[take]) {
		return false
	}
	if p.lethalAttackAhead(st) && st.moveTargetsActiveCreature(moves[take]) {
		// #10413: removal at the coming attack shrinks it.
		return false
	}
	save := p.strandedShieldSave(st, moves, take)
	return save > 0 && save > holdRemovalShare*takeVal
}

// redirectStrandsShield reports whether atBestPick's move of a cast from
// an attacker, moves[from], to a pick outside the combat, moves[to], would
// strand such a fog: the attacker's removal saves some of the damage, and
// the card's best pick is still held for a later window.
func (p *Policy) redirectStrandsShield(st *state, moves []legal.Move, from, to int) bool {
	if from < 0 || from >= len(moves) || to < 0 || to >= len(moves) ||
		!st.moveTargetsCombat(moves[from]) || st.moveTargetsCombat(moves[to]) {
		return false
	}
	return p.strandedShieldSave(st, moves, to) > 0
}
