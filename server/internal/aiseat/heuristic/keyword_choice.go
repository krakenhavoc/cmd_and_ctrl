package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keyword_choice.go is Config.PriceKeywordChoices (#7554): "gains your
// choice of reach, trample, or haste until end of turn", priced by what
// each keyword does now.
//
// Shifting Ceratops' "{G}: This creature gains your choice of reach,
// trample, or haste until end of turn" declared only the `pump` answer, so
// the row kept the flat ActivateBase, and the question it asks as it
// resolves (CR 608.2d) said nothing about its options, so the enumerator's
// first, reach, always won. data53 (#3615) saw six {G} spent on reach in
// the bot's own postcombat main phase, and haste never taken on the turn it
// entered.
//
// The catalog now says both: the row's pump, or the target entry's, lists
// the keywords in `one_of`, and each option of the question carries its
// keyword and who gains it (`grants`, `grants_to`). With the switch:
//
//   - a row that gives its own source one is worth the best of them
//     (keywordGain), in place of ActivateBase, and nothing when none does
//     anything now. One already on the stack is waited for;
//   - a targeted grant of one adds the best of them to what the entry was
//     worth without (temporaryBenefitValue);
//   - the answer to the question is the keyword worth the most over the
//     creatures that gain it.
//
// Before the bot's attack a keyword is worth the attack it adds
// (pumpAttackGain): haste only for a creature that cannot attack without
// it, trample and evasion only past creatures that would block. While
// opponents attack the bot, reach, flying or shadow is worth the block it
// opens that the creature could not make. Once blocks are declared,
// evasion is too late (CR 509.1h) and first strike, deathtouch, trample,
// lifelink and the like are worth the difference they make to that combat.
// With a removal on the stack, or a lethal combat, a keyword that saves the
// creature is worth the save (grantSave). A keyword it already has is worth
// nothing. Banding is not priced.
//
// Off (BaselineConfig and the arena's `heuristic-keywordchoiceflat`), the
// row keeps ActivateBase and the first option wins.

// keywordChoiceValue prices a row of the bot's own that gives its source
// one keyword of its controller's choice until end of turn. False when the
// Config or the row does not price one.
func (p *Policy) keywordChoiceValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, targets int) (float64, bool) {
	if !p.cfg.PriceKeywordChoices || src == nil || row == nil || row.Purpose == nil || targets > 0 || src.Controller != st.me {
		return 0, false
	}
	pump := row.Purpose.Pump
	if pump == nil || len(pump.OneOf) == 0 || !isCreature(src) {
		return 0, false
	}
	if st.activationsFrom(src.InstanceID, -1) > 0 {
		return redundantGrant, true
	}
	if pump.Toughness < 0 && shrinkKills(src, pump) {
		// Argivian Avenger's -1/-1 would kill it.
		return -st.permanentValue(src), true
	}
	return p.bestKeywordGain(st, src, pump), true
}

// bestKeywordGain is what the best of pump's OneOf keywords is worth on c,
// zero when none does anything.
func (p *Policy) bestKeywordGain(st *state, c *protocol.CardView, pump *protocol.PumpView) float64 {
	best := 0.0
	for _, kw := range pump.OneOf {
		best = max(best, p.keywordGain(st, c, kw, pump))
	}
	return best
}

// keywordOptionValue is the answer to a "gains your choice of …" question:
// what the option's keyword is worth over the creatures that gain it. ok is
// false for a question whose options name no keyword.
func (p *Policy) keywordOptionValue(st *state, ch *protocol.PendingChoiceView, index *int) (float64, string, bool) {
	if !p.cfg.PriceKeywordChoices || ch == nil || index == nil || *index < 0 || *index >= len(ch.PickOptions) ||
		!slices.ContainsFunc(ch.PickOptions, func(o protocol.PickOptionView) bool { return o.Grants != "" }) {
		return 0, "", false
	}
	opt := ch.PickOptions[*index]
	if opt.GrantsStays {
		// #7834: a keyword counter (keyword_counter_pick.go).
		return p.keywordCounterOptionValue(st, opt)
	}
	if opt.Grants == "" {
		return 0, "keyword choice: not priced", true
	}
	v := 0.0
	for _, id := range opt.GrantsTo {
		v += p.keywordGain(st, st.bf[id], opt.Grants, nil)
	}
	if v <= 0 {
		return 0, "keyword choice: " + opt.Grants + " does nothing now", true
	}
	return v, "keyword choice: " + opt.Grants, true
}

// keywordGain is what giving the bot's creature c keyword kw until end of
// turn is worth now, with the power and toughness `with` changes beside it
// (nil for none). Never below zero.
func (p *Policy) keywordGain(st *state, c *protocol.CardView, kw string, with *protocol.PumpView) float64 {
	if c == nil || c.Controller != st.me || !isCreature(c) || hasKeyword(c, kw) {
		return 0
	}
	grant := &protocol.PumpView{Keywords: []string{kw}}
	if with != nil {
		grant.Power, grant.Toughness = with.Power, with.Toughness
	}
	gain := 0.0
	switch {
	case st.step == "declare_blockers" && inCombat(c):
		gain = p.blockedKeywordGain(st, c, grant)
	case st.myTurn:
		gain = p.attackKeywordGain(st, c, kw, grant)
	case st.step == "declare_attackers":
		gain = p.openedBlockGain(st, c, kw, grant)
	}
	if saved, ok := p.grantSave(st, c, grant); ok {
		gain = max(gain, saved)
	}
	return max(gain, 0)
}

// attackKeywordGain is keywordGain in the bot's own turn before blocks: the
// attack the keyword adds.
func (p *Policy) attackKeywordGain(st *state, c *protocol.CardView, kw string, grant *protocol.PumpView) float64 {
	switch kw {
	case "haste":
		if c.AttackingTarget != "" || !c.SummoningSick || p.hasteTooLate(st) {
			return 0
		}
	case "vigilance":
		// The creature stays an untapped blocker for the attack it makes.
		if c.AttackingTarget != "" || !p.attacksThisTurn(st, c) {
			return 0
		}
		return tappedBlocker
	case "menace":
		// Two blockers or none (CR 702.111b): unblockable where no
		// opponent has two that could block it. attackValue reads no
		// menace, so elsewhere it is not priced.
		for _, o := range st.opps {
			if n := st.ableBlockers(o.ID, c); n >= 2 {
				return 0
			}
		}
		grant.CantBeBlocked = true
	}
	gain, _ := p.pumpAttackGain(st, c, grant)
	if kw == "double strike" {
		// attackValue counts one strike of an unblocked attacker's
		// damage: the second is its power again.
		twice, _ := p.pumpAttackGain(st, c, &protocol.PumpView{Power: 2*grant.Power + combatPower(c), Toughness: grant.Toughness})
		gain = max(gain, twice)
	}
	return gain
}

// attacksThisTurn reports whether c can still be declared as an attacker
// this turn at a seat worth attacking.
func (p *Policy) attacksThisTurn(st *state, c *protocol.CardView) bool {
	if c.Tapped || c.SummoningSick || hasKeyword(c, "defender") || hasRestriction(c, "cant_attack") {
		return false
	}
	if st.step != "precombat_main" && st.step != "begin_combat" && !st.beforeAttackers() {
		return false
	}
	for _, o := range st.opps {
		declared, power := declaredAgainst(st, o.ID, p.cfg.FocusNeedsValue)
		if v, _ := p.attackValue(st, c, o, declared, power); v > 0 && p.grantReaches(st, c, o.ID) {
			return true
		}
	}
	return false
}

// ableBlockers counts seat def's untapped creatures that could block atk.
func (st *state) ableBlockers(def string, atk *protocol.CardView) int {
	n := 0
	for _, b := range defenderBlockers(st, def) {
		if couldBlock(st, def, atk, b) {
			n++
		}
	}
	return n
}

// openedBlockGain is keywordGain once opponents' attackers are declared and
// before the bot blocks: the best block c can make with the keyword less
// the best it can make without. Only a keyword that lets it block something
// it could not is worth anything here; the others wait for the blocks.
func (p *Policy) openedBlockGain(st *state, c *protocol.CardView, kw string, grant *protocol.PumpView) float64 {
	if kw != "reach" && kw != "flying" && kw != "shadow" || c.Tapped || c.BlockingTarget != "" || st.myEval == nil {
		return 0
	}
	up := pumped(c, []*protocol.PurposeView{{Pump: grant}})
	return p.bestBlockGain(st, up) - p.bestBlockGain(st, c)
}

// bestBlockGain is the best block creature b could make of an attacker at
// the bot: the kill and the damage it stops, less b when it dies, and
// LethalBonus when the attack is lethal without the block and not with it.
func (p *Policy) bestBlockGain(st *state, b *protocol.CardView) float64 {
	incoming := 0
	for _, a := range st.bfCards() {
		if st.atUs(a.AttackingTarget) {
			incoming += combatPower(a)
		}
	}
	best := 0.0
	for _, a := range st.bfCards() {
		if !st.atUs(a.AttackingTarget) || !couldBlock(st, st.me, a, b) {
			continue
		}
		stopped := combatPower(a)
		if hasKeyword(a, "trample") {
			stopped = min(stopped, trampleAbsorb(a, b))
		}
		v := float64(stopped) * st.w.MarginalLife(st.myEval.Life)
		if incoming >= st.myEval.Life && incoming-stopped < st.myEval.Life && !st.myEval.CantLoseLife {
			v += p.cfg.LethalBonus
		}
		blockerKills, attackerKills := st.soloExchange(a, b, p.cfg.AttackStrikeOrder)
		if blockerKills {
			v += p.blockKillValue(st, a)
		}
		if attackerKills {
			v -= p.blockerLoss(st, b)
		}
		best = max(best, v)
	}
	return best
}

// blockedKeywordGain is keywordGain once blocks are declared, for a
// creature in that combat: what the combat gives with the grant less what
// it gives without.
func (p *Policy) blockedKeywordGain(st *state, c *protocol.CardView, grant *protocol.PumpView) float64 {
	up := pumped(c, []*protocol.PurposeView{{Pump: grant}})
	return p.combatOutcome(st, up) - p.combatOutcome(st, c)
}

// combatOutcome is what the declared combat of c, the bot's attacker or
// blocker, is worth to the bot: the opposing creatures it kills, less c
// when it dies, the damage through to the defending player and lifelink's
// life. c may be a changed copy of the creature on the battlefield.
func (p *Policy) combatOutcome(st *state, c *protocol.CardView) float64 {
	v, dealt := 0.0, combatPower(c)
	if hasKeyword(c, "double strike") {
		dealt *= 2
	}
	if c.BlockingTarget != "" {
		atk := st.bf[c.BlockingTarget]
		if atk == nil {
			return 0
		}
		group := slices.Clone(blockersOn(st, atk.InstanceID))
		for i, b := range group {
			if b.InstanceID == c.InstanceID {
				group[i] = c
			}
		}
		if gangKills(atk, group) {
			v += p.blockKillValue(st, atk)
		}
		if containsCard(p.blockLosses(st, atk, group), c) {
			v -= p.blockerLoss(st, c)
		}
	} else {
		blockers := blockersOn(st, c.InstanceID)
		for _, b := range st.losses(c, blockers) {
			v += p.blockKillValue(st, b)
		}
		through := dealt
		if len(blockers) > 0 {
			if gangKills(c, blockers) {
				v -= p.blockerLoss(st, c)
			}
			if !hasKeyword(c, "trample") {
				through = 0
			}
			for _, b := range blockers {
				through -= trampleAbsorb(c, b)
			}
		}
		for _, o := range st.opps {
			if through > 0 && o.ID == c.AttackingTarget {
				v += float64(through) * p.cfg.DamageToOpponent
				if through >= o.Life && !(p.cfg.ReadLockedLife && o.CantLoseLife) {
					v += p.cfg.LethalBonus
				}
			}
		}
	}
	if hasKeyword(c, "lifelink") && st.myEval != nil {
		v += float64(dealt) * st.w.MarginalLife(st.myEval.Life)
	}
	return v
}
