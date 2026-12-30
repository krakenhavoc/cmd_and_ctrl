package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// pick_by_outcome.go is Config.PickByOutcome (#6719): a target prompt of
// the bot's own trigger is priced by what the trigger does to the pick in
// cases that were priced by the size of the creature alone. It also holds
// PriceLandAuras and HoldThroughEquip, #6719's two other slices.
//
//   - The kill it opens. Grasp of Fate exiled a tapped 8/8 over the
//     untapped 6/6 that stood between the bot's attackers and a seat on 1
//     life (judged-5ca70239-1332-s2). A pick that leaves the battlefield in
//     the bot's own turn before attackers is also worth LethalBonus when
//     the bot's all-in swing at its controller (lethalPushAs, which counts
//     an attack tax) kills only without it.
//   - Damage equal to a power. Pyrogoyf's "that creature deals damage equal
//     to its power to any target" declared no amount, so every creature was
//     priced as removed and an opposing commander at #2679's cap
//     (judged-433816ea-1059-s2). The trigger now declares
//     DamageIsEnteredPower and is priced as damage of that power: a creature
//     it does not kill is a chip.
//   - A commander that damage kills counts at what the recast costs its
//     owner (blockerKillValue, #7316). The trigger is already happening, so
//     the cap, which answers whether to spend a card, does not apply.
//   - A -1/-1 counter on a creature the bot has goaded. That creature
//     attacks somebody else if it can (CR 701.15b), so the power it loses
//     is no use to the bot; only the toughness counts
//     (judged-be2a9f7d-1415-s1, a Bird goaded by the bot's Rendmaw over
//     Atraxa).

// enteredPower is the least power among the bot's creatures that came
// under its control this turn, one of which set the trigger off: the
// prompt does not say which. ok is false when there is none.
func (st *state) enteredPower() (int, bool) {
	n, ok := 0, false
	for _, c := range st.bfCards() {
		if c.Controller != st.me || !isCreature(c) || !c.SummoningSick {
			continue
		}
		if pw := max(c.Power, 0); !ok || pw < n {
			n, ok = pw, true
		}
	}
	return n, ok
}

// enteredPowerEntry is e with Damage set to that power, when e declares
// DamageIsEnteredPower. ok is false when the rule has no opinion: the
// Config is off, or no creature that entered this turn has power.
func (p *Policy) enteredPowerEntry(st *state, e *protocol.TargetPurposeView) (*protocol.TargetPurposeView, bool) {
	if e == nil || !e.DamageIsEnteredPower {
		return e, true
	}
	n, ok := st.enteredPower()
	if !p.cfg.PickByOutcome || !ok || n <= 0 {
		return nil, false
	}
	out := *e
	out.DamageIsEnteredPower = false
	out.Damage = n
	return &out, true
}

// recastKill is what a commander the declared entered power kills is worth
// over its capped price: blockerKillValue, what the recast costs its owner.
func (p *Policy) recastKill(st *state, src *protocol.CardView, pu *protocol.PurposeView, targets []targetRef) float64 {
	if !p.cfg.PickByOutcome || len(*pu.Targets) != 1 || !(*pu.Targets)[0].DamageIsEnteredPower {
		return 0
	}
	n, _ := st.enteredPower()
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind == "player" || c == nil || c.Controller == st.me || !c.IsCommander || !damageKills(src, c, n) {
			continue
		}
		v += max(st.blockerKillValue(p.cfg, c)-st.cardTargetValue(p.cfg, t.ID), 0)
	}
	return v
}

// pickOpensKill is LethalBonus when, with the picks of the bot's own prompt
// gone, the bot's attack this turn kills their
// controller and did not before. It is added only to the generic target
// price, which already reads an opposing pick as removed.
func (p *Policy) pickOpensKill(st *state, ch *protocol.PendingChoiceView, targets []targetRef) float64 {
	if !p.cfg.PickByOutcome || ch == nil || !st.myTurn || !attackAhead(st.step) {
		return 0
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me {
		return 0
	}
	var gone []*protocol.CardView
	for _, t := range targets {
		if c := st.bf[t.ID]; t.Kind != "player" && c != nil && c.Controller != st.me && isCreature(c) {
			gone = append(gone, c)
		}
	}
	if len(gone) == 0 {
		return 0
	}
	if st.attackOffers == nil {
		// This window offers no attacks to read, so the restrictions say
		// who may attack whom (Alexios "can't attack its owner").
		st.attackOffers = st.unrestrictedAttacks()
		defer func() { st.attackOffers = nil }()
	}
	for _, o := range st.opps {
		if !slices.ContainsFunc(gone, func(c *protocol.CardView) bool { return c.Controller == o.ID && !c.Tapped }) || p.lethalPushAs(st, o, nil) {
			continue
		}
		st.noBlock = map[string]bool{}
		for _, c := range gone {
			st.noBlock[c.InstanceID] = true
		}
		kills := p.lethalPushAs(st, o, nil)
		st.noBlock = nil
		if kills {
			return p.cfg.LethalBonus
		}
	}
	return 0
}

// unrestrictedAttacks is which of the bot's creatures may attack each
// opponent, by the restrictions the view shows on them.
func (st *state) unrestrictedAttacks() map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for _, o := range st.opps {
		out[o.ID] = map[string]bool{}
	}
	for _, c := range st.bfCards() {
		if c.Controller != st.me || !isCreature(c) || hasRestriction(c, "cant_attack") {
			continue
		}
		for id := range out {
			out[id][c.InstanceID] = !slices.ContainsFunc(c.AttackTargetRestrictions, func(r protocol.AttackTargetRestrictionView) bool { return r.Player == id })
		}
	}
	return out
}

// goadedShrinkLoss is what n -1/-1 counters that do not kill c take from
// it, for the bot: with Config.PickByOutcome a creature the bot has goaded
// loses only toughness.
func (p *Policy) goadedShrinkLoss(st *state, c *protocol.CardView, n int) float64 {
	if !p.cfg.PickByOutcome || !st.goadedByMe(c.InstanceID) {
		return p.shrinkLoss(st, c, n)
	}
	less := *c
	less.Toughness = c.Toughness - n
	return max(st.w.CreatureValue(c)-st.w.CreatureValue(&less), 0)
}

// equipIsNoReason is Config.HoldThroughEquip (#6719): an opponent's Equip
// on the stack at the held removal's pick does not release the removal.
//
// #6691 releases held removal when an opponent's item targets its pick,
// since the item may protect it. An Equip that does not costs its
// controller the equip mana and no more, and the creature can still be
// removed when it matters: Path to Exile went at a 2/3 on turn 3 because a
// Skullclamp was moving onto it (judged-2c442c5b-324-s0).
//
// Two Equips still release it: one that gives the pick a shield, and one
// with a triggered ability of its own unless the removal exiles, since
// Skullclamp draws two cards when the creature dies.
func (st *state) equipIsNoReason(cfg Config, card *protocol.CardView, it *protocol.StackItemView) bool {
	if !cfg.HoldThroughEquip || it.Kind != "activated" || !strings.HasPrefix(strings.ToLower(it.Label), "equip") {
		return false
	}
	eq := st.bf[it.SourceCardID]
	if eq == nil || !isEquipment(eq) || eq.Unimplemented {
		return false
	}
	grant, ok := readEquipGrant(eq)
	if !ok {
		return false // what it does to its host is not read
	}
	keywords := grant.keywords
	for i := range eq.KeywordGrants {
		keywords = append(keywords, eq.KeywordGrants[i].Keyword)
	}
	if slices.ContainsFunc(keywords, shieldKeyword) {
		return false
	}
	exiles := card != nil && card.Purpose != nil && card.Purpose.RemovesByExile
	return exiles || !slices.ContainsFunc(eq.AbilityRows, func(r protocol.AbilityRowView) bool { return r.Kind == "triggered" })
}

// shieldKeyword reports a keyword that can stop removal: "protection from
// red", "ward {2}" and the plain ones.
func shieldKeyword(k string) bool {
	word, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(k)), " ")
	return slices.Contains([]string{"hexproof", "shroud", "indestructible", "protection", "ward"}, word)
}

// landAuraValue is Config.PriceLandAuras (#6719): what an Aura on its own
// controller's land is worth as a removal target.
//
// An attached Aura is priced at Weights.AttachedAura because its host's
// power, toughness and abilities already show what it does (#727). A land's
// price does not: Tarmogoyf Nest, a token every turn for two mana, was
// 0.10 and a Mind Stone 1.00 (judged-d8a76f65-595-s1). Such an Aura counts
// as the enchantment it is.
func (st *state) landAuraValue(cfg Config, c *protocol.CardView, base float64) float64 {
	if !cfg.PriceLandAuras || c.AttachedTo == nil || !isType(c, "aura") {
		return base
	}
	host := st.attach.hostOf(c)
	if host == nil || !isLand(host) || isCreature(host) || AttachmentRole(c, host) != AttachBuff || host.Controller != c.Controller {
		return base
	}
	return max(base, st.w.utilityPermanentValue(c))
}
