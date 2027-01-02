package heuristic

import (
	"fmt"
	"math"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// held_pick.go is #6767's Config.KeepBestPick: one removal card, two
// prices.
//
// The hold rules (hold_removal.go, keep_answers.go) decide pick by pick.
// The cast of a card at its best pick could be held for an opponent's
// turn while the same card at a weaker pick was not, because that pick
// was a noncreature permanent, or removing it opened an attack. The bot
// then cast the card now, at the weaker pick, and the strong one stayed.
// In 111 lost games against the pin (#3615 round 11, seeds 11000–11041)
// the bot cast removal at a pick 1.5 or more below the card's best 49
// times: Path to Exile at Gray Merchant (1.77) with Hydroid Krasis on
// offer (10.75), Utter End at Sol Ring (3.60) over Woe Strider (9.16),
// Void Rend at a Clue (1.56) over Tireless Tracker (6.72), Murder at Syr
// Konrad (3.40) over Uro (11.29).
//
// The card is spent now either way, so it is spent at its best pick: when
// the window's decision (its single move or the plan's first) casts the
// card at a pick priced more than HeldPickMargin below the card's best
// held cast, the decision casts it at that pick instead. Holding the card
// instead was measured and lost games: a held answer often never fires
// (#6770). A pick in combat against the bot was left alone: removing an
// attacker now saves this combat's damage, which its price does not
// count. With Config.BestPickInCombat an attacker at the bot is compared
// too, its price plus that damage's (attackerSaved).

// HeldPickMargin is how much less a pick may be worth than the card's
// best held pick and still be the pick.
const HeldPickMargin = 1.0

// InCombatPickRatio is how many times an attacker's price, plus the
// life its damage costs, the card's best held pick must be worth before
// the card leaves the attacker for it (Config.BestPickInCombat). Every
// judged16 window was at least twice; a 6/6 attacker beside a 6/6 flier
// at home is not moved.
const InCombatPickRatio = 2.0

// heldPick is one held cast's price, kept so decideGeneral does not
// price it twice.
type heldPick struct {
	value  float64
	reason string
}

// heldPickAt is a card's best held cast: its move index and price.
type heldPickAt struct {
	index int
	value float64
	// sweep says the cast is an untargeted sweep the sweep hold keeps
	// (held_sweep_pick.go, #10369).
	sweep bool
}

// noteHeldPicks prices every cast this window holds for an opponent's
// turn, sets st.heldPickBest to the best of them per card, and returns
// the prices by move index.
func (p *Policy) noteHeldPicks(st *state, moves []legal.Move) map[int]heldPick {
	st.heldPickBest = nil
	if !p.cfg.KeepBestPick {
		return nil
	}
	var out map[int]heldPick
	for i := range moves {
		m := moves[i]
		if m.Kind != legal.KindCast || !p.holdsRemoval(st, m) {
			continue
		}
		v, reason := p.valueOf(st, m)
		if out == nil {
			out = map[int]heldPick{}
			st.heldPickBest = map[string]heldPickAt{}
		}
		out[i] = heldPick{value: v, reason: reason}
		id := decode[castParams](m.Params).InstanceID
		if b, ok := st.heldPickBest[id]; !ok || v > b.value {
			st.heldPickBest[id] = heldPickAt{index: i, value: v, sweep: st.heldSweepCast(m)}
		}
		// #9120 (discard_held_up.go): a discard later this turn keeps it.
		p.noteDiscardHold(st, id, v)
	}
	return out
}

// bestPickOf returns the index of the card's best held cast when m casts
// the same card, is not held itself, and is priced (v) more than
// HeldPickMargin below it.
func (p *Policy) bestPickOf(st *state, m legal.Move, v float64) (int, bool) {
	j, ok := p.bestPickAny(st, m, v)
	if ok && p.cfg.HeldSweepKeepsCard && st.heldPickBest[decode[castParams](m.Params).InstanceID].sweep {
		// #10369 (held_sweep_pick.go): not onto a sweep the sweep hold
		// keeps; heldSweepWaits holds the weak pick instead.
		return 0, false
	}
	return j, ok
}

// bestPickAny is bestPickOf before #10369's sweep exception.
func (p *Policy) bestPickAny(st *state, m legal.Move, v float64) (int, bool) {
	if !p.cfg.KeepBestPick || len(st.heldPickBest) == 0 || m.Kind != legal.KindCast {
		return 0, false
	}
	cp := decode[castParams](m.Params)
	best, ok := st.heldPickBest[cp.InstanceID]
	if !ok || best.value <= v+HeldPickMargin || p.holdsRemoval(st, m) {
		return 0, false
	}
	// #10060 (stack_fight_reflect.go): a pick whose removal stops an
	// opponent's fight reflecting damage at the bot is compared as an
	// attacker in combat with it is (its price already holds the damage).
	if best.value <= InCombatPickRatio*v && p.answersReflectFight(st, m) {
		return 0, false
	}
	// #10375 (drain_punisher_hold.go): and so is one that stops a drain
	// looping at the bot.
	if best.value <= InCombatPickRatio*v && p.stoppedDrain(st, m) > 0 {
		return 0, false
	}
	for _, t := range cp.Targets {
		if t.Kind != "card" || !st.inCombatWithMe(t.ID) {
			continue
		}
		saved, ok := p.attackerSaved(st, t.ID)
		if !ok {
			saved, ok = p.walkerAttackerSaved(st, t.ID)
		}
		idle := false
		if !ok {
			saved, ok = p.blockerSaved(st, t.ID)
			// #8935: a blocker whose removal saves nothing is a pick
			// like one out of combat (Config.BestPickIdleBlocker).
			idle = ok && saved == 0 && p.cfg.BestPickIdleBlocker
		}
		if w := v + saved; !ok || best.value <= w+HeldPickMargin || (!idle && best.value <= InCombatPickRatio*w) {
			return 0, false
		}
	}
	if opens, ok := p.openedRelease(st, m); ok && best.value <= v+opens+HeldPickMargin {
		// opened_pick.go (#9038): the attack it opens is its reason.
		return 0, false
	}
	if p.stackRelease(st, m) && best.value <= InCombatPickRatio*v {
		// response_pick.go (#9038): the stack item it answers is its reason.
		return 0, false
	}
	return best.index, true
}

// weakPickWaits reports whether m, priced v, is a cast in the bot's own turn
// at noncreature permanents alone, of a card held at a better pick whose hold
// is worth as much as v (Config.WeakPickKeepsCard, #7631).
//
// No hold covers a noncreature pick, so any such pick over the bar let the
// card go, and bestPickOf then moved the cast to the held pick: Abrade at
// Commander's Sphere (+1.20) became Abrade at a 2/2 Archivist of Oghma
// (+2.62) at sorcery speed (seed 11500100), the cast hold_removal.go had just
// held. The hold is worth holdRemovalShare of its cast, as holdUp and
// takeSpendsHeld price it, so a free pick worth no more than that is no
// reason to spend the card now. A better one still is: holding the card for
// its best pick whatever the free pick is worth was measured twice, and lost
// or gained nothing (#6767). So is a best pick worth KeepAnswerThreat or more:
// that is a real threat, and KeepBestPick removes it now as before. Held, the
// bot went on to spend the mana that paid Diluvian Primordial's ward and took
// a 1/1 with Withering Torment instead (seed 11500100).
func (p *Policy) weakPickWaits(st *state, m legal.Move, v float64) bool {
	if p.heldSweepWaits(st, m, v) {
		// #10369 (held_sweep_pick.go): the card waits for its held sweep.
		return true
	}
	if !p.cfg.WeakPickKeepsCard || !p.cfg.KeepBestPick || !st.myTurn || m.Kind != legal.KindCast || st.opponentOnStack() {
		return false
	}
	cp := decode[castParams](p.withoutOwnLosses(st, m).Params) // #9467
	best, ok := st.heldPickBest[cp.InstanceID]
	if !ok || best.value >= p.cfg.KeepAnswerThreat || v > holdRemovalShare*best.value || len(cp.Targets) == 0 {
		return false
	}
	for _, t := range cp.Targets {
		bc := st.bf[t.ID]
		if t.Kind != "card" || bc == nil || bc.Controller == st.me || isCreature(bc) {
			return false
		}
	}
	return true
}

// attackerSaved is what removing the attacker id saves this combat
// (Config.BestPickInCombat): the life curve's price of its combat damage
// on top of everything else attacking the bot, or on its commander-damage
// track when that costs more. ok is false with the switch off, or when
// the pick is in combat with the bot some other way (a blocker, or an
// attacker at one of the bot's permanents: walkerAttackerSaved): that
// combat's worth is not priced here.
//
// #3615's judged16 round found 63 windows in 52 games where an attacker
// was answered at a price 2.0 or more below the same card's held best
// pick, nearly all in an opponent's declare-attackers step: Deadly
// Rollick at a 1/1 Plant (+2.68) with Avenger of Zendikar at home
// (+51.50), Swords to Plowshares at a 2/4 (+4.52) over a 12/12 Ghalta
// (+18.19). The attacker's few points are worth less than the card. The
// best pick must be worth InCombatPickRatio times the attacker and its
// damage, and HeldPickMargin more.
func (p *Policy) attackerSaved(st *state, id string) (float64, bool) {
	atk := st.bf[id]
	if !p.cfg.BestPickInCombat || atk == nil || !st.atUs(atk.AttackingTarget) || st.seat == nil || st.myEval == nil {
		return 0, false
	}
	through := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me && st.atUs(c.AttackingTarget) && !st.leavesCombat(c.InstanceID) {
			through += combatPower(c)
		}
	}
	power := combatPower(atk)
	if st.leavesCombat(id) {
		// #8380 (combat_removal_pending.go): the bot's own Labyrinth
		// already takes it out of combat.
		power = 0
	}
	life := st.myEval.Life
	saved := st.w.LifeCostValue(life, through) - st.w.LifeCostValue(life, through-power)
	if through >= life {
		// The attack is lethal as it stands: answer it, unless the bot's
		// blocks can't keep it alive without this attacker either
		// (held_pick_doomed.go): then the pick saves nothing here.
		if st.lethalPastBlocks(id, life) {
			return 0, true
		}
		return 0, false
	}
	return max(saved, p.commanderSavedAny(st, atk, power)), true
}

// walkerAttackerSaved is what removing the attacker id saves this combat
// when it attacks the bot's planeswalker (Config.BestPickAtWalkers): the
// planeswalker it would kill, or the share of its loyalty, as a block
// there is priced (walkerKept). ok is false with the switch off, and for
// an attacker already blocked, whose removal may save the blocker too:
// that pick is answered as before.
//
// bot60 (#6767, seed 600021, T13): Pongify went at Yuma, Proud Protector
// (+3.12), attacking a Jace on 2 loyalty, with Avenger of Zendikar
// (+81.61) held at home on the same seat.
func (p *Policy) walkerAttackerSaved(st *state, id string) (float64, bool) {
	atk := st.bf[id]
	if !p.cfg.BestPickAtWalkers || atk == nil || atk.Controller == st.me || len(blockersOn(st, id)) > 0 {
		return 0, false
	}
	return p.walkerKept(st, atk, connects(atk, nil), 0)
}

// blockerSaved is what removing the blocker id saves this combat
// (Config.BestPickBlockers): each of the bot's attackers it blocks that
// its blockers kill with it and do not kill without it, at the
// attacker's body, and the damage a trampler it blocks would put through
// in its place (all of it when it blocks alone, CR 702.19e). A blocker
// removed from a creature without trample saves no damage: that
// creature stays blocked (CR 509.1h). ok is false with the switch off,
// for a pick that blocks none of the bot's attackers, or when the
// trample damage it lets through would reach the defender's life: that
// is a kill, answered as before.
//
// judged16 (#3615, T3 seed 81307, window 99f7bbe5-587): in its own
// declare blockers step wubrg-dragons cast Mortify at a 0/2 Ornithopter
// blocking a Dragon it could not hurt (+2.52), with Lyra Dawnbringer
// held (+12.58). The Ornithopter's removal saved nothing.
//
// #8935 (Config.BestPickIdleBlocker): when it saves nothing, bestPickOf
// drops InCombatPickRatio. judged110's seed 11000200, round 7: three 2/2
// Warriors blocked heuristic3's Meren of Clan Nel Toth (3/4), and its
// free Deadly Rollick went at one of them (+3.30), Lamentation held
// (+5.82), under twice the Warrior's price. The other two Warriors
// still killed Meren.
func (p *Policy) blockerSaved(st *state, id string) (float64, bool) {
	blk := st.bf[id]
	if !p.cfg.BestPickBlockers || blk == nil || blk.Controller == st.me {
		return 0, false
	}
	blocked := blk.BlockingTargets
	if len(blocked) == 0 && blk.BlockingTarget != "" {
		blocked = []string{blk.BlockingTarget}
	}
	saved, any := 0.0, false
	for _, aid := range blocked {
		atk := st.bf[aid]
		if atk == nil || atk.Controller != st.me {
			continue
		}
		any = true
		blockers := blockersOn(st, aid)
		others := make([]*protocol.CardView, 0, len(blockers))
		for _, b := range blockers {
			if b.InstanceID != id {
				others = append(others, b)
			}
		}
		if gangKills(atk, blockers) && !gangKills(atk, others) {
			saved += st.w.CreatureValue(atk)
		}
		if !hasKeyword(atk, "trample") {
			continue
		}
		through := combatPower(atk)
		if len(others) > 0 {
			through = min(through, max(lethalFrom(atk, blk), 0))
		}
		if through <= 0 {
			continue
		}
		if def := st.evals[atk.AttackingTarget]; def != nil && through >= def.Life {
			return 0, false
		}
		saved += float64(through) * p.cfg.DamageToOpponent
	}
	return saved, any
}

// commanderSavedAny is commanderSaved without the block switch: what
// power points of an attacking commander's damage are worth on its
// commander-damage track.
func (p *Policy) commanderSavedAny(st *state, atk *protocol.CardView, power int) float64 {
	if atk == nil || !atk.IsCommander || power <= 0 {
		return 0
	}
	lethal := 21
	if s := st.view.Settings; s != nil && s.CommanderDamage > 0 {
		lethal = s.CommanderDamage
	}
	left := lethal - st.seat.CommanderDamage[atk.InstanceID]
	if power >= left {
		return math.Inf(1)
	}
	return st.w.LifeCostValue(left, power)
}

// atBestPick moves decision d to the card's best held pick when d casts
// the card at a weaker one (bestPickOf). A plan member at d's move is
// moved with it.
func (p *Policy) atBestPick(st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, []aiseat.PlanMember) {
	if d.Index < 0 || d.Index >= len(moves) || d.Index >= len(st.generalVals) {
		return d, plan
	}
	j, ok := p.bestPickOf(st, moves[d.Index], st.generalVals[d.Index])
	if !ok {
		// #10382 (held_attacker_pick.go): onto a held attacker that stops
		// as much of the combat's damage.
		j, ok = p.heldAttackerPick(st, moves, d.Index)
	}
	if ok && p.untapHexproofLosesWindow(st, moves[d.Index]) && !p.heldPickKillsAlone(st, moves[j]) &&
		// #10457 (hexproof_pick_ratio.go): unless the held pick is worth
		// more than three times as much.
		!p.heldPickOutweighsWindow(st, moves[d.Index], st.generalVals[d.Index]) {
		// #10007 (hold_untap_hexproof.go): the pick can be targeted only
		// now; the held picks can be answered on the turn they wait for.
		return d, plan
	}
	if !ok || p.redirectStrandsShield(st, moves, d.Index, j) {
		// #8197 (attack_shield_hold.go): not off an attacker, onto a pick
		// outside the combat, with a fog's mana.
		return d, plan
	}
	for k := range plan {
		if plan[k].Index == d.Index {
			plan[k].Index, plan[k].Label = j, moves[j].Label
		}
	}
	return aiseat.Decision{Index: j, Reason: fmt.Sprintf("%s; at the card's best pick (+%.2f)", d.Reason, st.heldPickBest[decode[castParams](moves[j].Params).InstanceID].value)}, plan
}
