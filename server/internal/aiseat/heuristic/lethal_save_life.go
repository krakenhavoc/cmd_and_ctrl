package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lethal_save_life.go is #10022's Config.LethalSaveKeepsLife (look25,
// seed 2525000, round 8, curated table 1).
//
// esper-control was on 5 life with no creature and 7 mana, and Syr
// Konrad (5) and Falkenrath Noble (2) attacked it: exactly lethal. Its
// hand held Sphinx's Revelation, Aetherize and Generous Gift. It cast
// the Revelation for X=4, all its mana (+23.60: the cards, plus
// DrawSavesFromLethal's shieldLethalSave for a life gain that outlives
// the attack), survived on 2 and died to the next turn's pings.
// Aetherize stops all 7 for 4 mana and leaves it on 5 with 3 open for
// the Gift, and the Revelation stays in hand. Aetherize was priced
// +1.23, the bodies it bounces: an attackers-only sweep earns no
// lethal-save credit in the declare attackers step.
//
// Each save was priced on its own: what the cast does, plus the flat
// credit for surviving. Nothing compared what each leaves the bot. With
// the switch on, when the combat damage coming at the bot kills it and
// the decision is a cast that saves it, the cast that saves it with the
// most life left after combat is taken instead, if any leaves more. The
// saves read are a life gain that outlives the attack (lifeGainSave),
// a removal of attackers that turns the damage survivable
// (attackerRemovalSkip) and an attackers-only sweep (isAttackBounce).
// A non-lethal attack is untouched, and so is a decision that saves
// nothing (a pass, or a cast that is not a save).

// lethalSaveLeft is the life the bot has after this combat if it casts
// m, and whether m saves it from combat damage that would kill it.
func (p *Policy) lethalSaveLeft(st *state, m legal.Move) (int, bool) {
	if m.Kind != legal.KindCast || st.myEval == nil {
		return 0, false
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil {
		return 0, false
	}
	life := st.myEval.Life
	if isAttackBounce(card) {
		skip := map[string]bool{}
		for i := range st.view.Battlefield.Cards {
			if a := &st.view.Battlefield.Cards[i]; st.atUs(a.AttackingTarget) {
				skip[a.InstanceID] = true
			}
		}
		if len(skip) == 0 || st.combatKills(skip, 0) {
			return 0, false
		}
		dmg, _ := st.incomingCombatDamage(skip)
		return life - dmg, true
	}
	if gain := castLifeGain(card, cp); gain > 0 && p.lifeGainSave(st, m) {
		dmg, _ := st.incomingCombatDamage(nil)
		return life + gain - dmg, true
	}
	targets := spellTargets(card, cp)
	if !p.cfg.CreditAttackerRemoval || len(targets) == 0 {
		return 0, false
	}
	entryOf := func(t targetRef) *protocol.TargetPurposeView { return castEntryFor(card, cp, t) }
	skip := p.attackerRemovalSkip(st, targets, entryOf, card)
	if skip == nil {
		return 0, false
	}
	for _, t := range targets {
		if p.giftPick(st, card, cp, t, entryOf) {
			// gift_attacker_save.go: a pick that only helps an attacker
			// removes nothing.
			return 0, false
		}
	}
	dmg, _ := st.incomingCombatDamage(skip)
	return life - dmg, true
}

// saveKeepingLife is Config.LethalSaveKeepsLife's choice between saves:
// the cast that saves the bot from lethal combat damage with the most
// life left after combat, when d is a save that leaves less.
func (p *Policy) saveKeepingLife(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.LethalSaveKeepsLife || d.Index < 0 || d.Index >= len(moves) || st.myEval == nil || st.myEval.CantLoseLife {
		return d, false
	}
	if !st.blocksKnown(p.cfg.EvasiveAttackSave) || !st.combatKills(nil, 0) {
		return d, false
	}
	left, ok := p.lethalSaveLeft(st, moves[d.Index])
	if !ok {
		return d, false
	}
	best, bestLeft := -1, left
	for k := range moves {
		if k == d.Index {
			continue
		}
		if l, ok := p.lethalSaveLeft(st, moves[k]); ok && l > bestLeft {
			best, bestLeft = k, l
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("survive lethal combat on %d life, over %s on %d (#10022)", bestLeft, moves[d.Index].Label, left)}, true
}
