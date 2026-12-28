package heuristic

import (
	"fmt"
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// push_spares.go — #8733 (Config.PushSparesHome): a creature with a {T}
// ability that the all-in kill doesn't need stays home.
//
// When lethalPush says the whole swing kills a seat, each attacker at it
// is priced LethalBonus plus the damage it adds past the seat's blocks
// (push_value.go, #6726), and the push skips what the attacker is worth
// at home: the crack-back (keepValue, #6608) and the casts its mana pays
// for (castManaCost, #7191). A mana creature that adds nothing still
// priced +25.00 and tapped. In bot228's 40 games, 100 of 475 push attacks
// were priced at exactly that, 9 of them by creatures with a {T} ability:
// Delighted Halfling and Birds of Paradise into six blockers at a seat
// the rest of the team killed (seed 228210, round 10), and an Arbor Elf
// beside the unblockable infect Hydra that made the kill alone, its
// controller on 9 life (seed 228001, round 8). Attacking taps the
// creature (CR 508.1f), and a tapped creature can't pay a {T} cost
// (CR 602.5a), so its mana and its ability are gone until it untaps.
// #7538 (attack_keeps_savers.go) does the same for Mother of Runes; this
// covers every {T} creature.
//
// The spares are the bot's creatures with a {T} mana or activated
// ability, without vigilance (attacking costs those nothing), that could
// still join the swing at the seat. They are tried with the most power
// first, then the most toughness, since the bigger body blocks better on
// the crack-back. Each one joins the set kept home if lethalPush still
// kills the seat with every creature in the set tapped. The check covers
// the whole kill (commander damage, poison, attack tokens, team pumps),
// not only the damage past the blocks, so where the kill needs one of two
// infect dorks, exactly one stays home. A creature without a {T} ability
// is left to the push as it was: which bodies make the kill is
// push_least.go's and lethal_assign.go's business.
//
// A spare keeps its push price less LethalBonus, which the kill earns
// without it, and pays its home charges. One that adds nothing stays home;
// one whose damage is worth more than its charges still goes. Its
// ordinary attack price would not do: an unblocked spare that kills alone
// reads "lethal" there and outbids the attacker the push wants. Once the
// needed attackers are declared the seat is secured (trimLethalPush), and
// #6970 (answerableKill) still sends spares as margin at a kill its
// defender can answer.

// pushSpares is the set of the bot's creatures that can stay home with
// the all-in swing at def still killing it. nil when there are none.
func (p *Policy) pushSpares(st *state, def *SeatEval) map[string]bool {
	var cands []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) || c.AttackingTarget != "" || c.Tapped || c.SummoningSick {
			continue
		}
		if !hasTapAbility(c) || hasKeyword(c, "vigilance") || hasKeyword(c, "defender") || !st.offeredAttack(p.cfg, def.ID, c.InstanceID) {
			continue
		}
		cands = append(cands, c)
	}
	if len(cands) == 0 {
		return nil
	}
	sort.SliceStable(cands, func(i, j int) bool {
		a, b := cands[i], cands[j]
		if pa, pb := combatPower(a), combatPower(b); pa != pb {
			return pa > pb
		}
		return a.Toughness > b.Toughness
	})
	home := map[string]bool{}
	for _, c := range cands {
		home[c.InstanceID] = true
		if !p.lethalPush(st.withTapped(home), def) {
			delete(home, c.InstanceID)
		}
	}
	if len(home) == 0 {
		return nil
	}
	return home
}

// pushSpare reports whether atk is one of pushSpares at def, memoised in
// memo for one decision.
func (p *Policy) pushSpare(st *state, def *SeatEval, atk *protocol.CardView, memo map[string]map[string]bool) bool {
	if !p.cfg.PushSparesHome || def == nil || atk == nil {
		return false
	}
	spares, ok := memo[def.ID]
	if !ok {
		spares = p.pushSpares(st, def)
		memo[def.ID] = spares
	}
	return spares[atk.InstanceID]
}

// pushSpareValue is a spare's price at a pushed seat: its push price v
// less LethalBonus, which the kill earns without it, less what it is worth
// at home (keepValue, #6608) and the casts its mana pays for
// (castManaCost, #7191).
func (p *Policy) pushSpareValue(st *state, home []*protocol.CardView, atk *protocol.CardView, v float64) (float64, string) {
	v -= p.cfg.LethalBonus
	reason := "all-in, not needed for the kill"
	if k := p.keepValue(st, home, atk); k > 0 {
		v -= k
		reason += fmt.Sprintf(" (needed at home −%.2f)", k)
	}
	if k := p.castManaCost(st, []*protocol.CardView{atk}); k > 0 {
		v -= k
		reason += fmt.Sprintf(" (its mana −%.2f)", k)
	}
	return v, reason
}
