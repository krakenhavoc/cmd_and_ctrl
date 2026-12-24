package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// army_damage_pick.go — #7449: Foray of Orcs' reflexive damage is the
// amassed Army's power.
//
// Foray of Orcs ("Amass Orcs 2. When you do, Foray of Orcs deals X
// damage to target creature an opponent controls, where X is the amassed
// Army's power") declares only Purpose{Amass: 2}. Its reflexive trigger
// has no catalog row, so its pick_target carries no SharedTargetKey and
// no declared entry, and its source is the sorcery in the graveyard: the
// pick fell through to targetsValue, which prices removal by the
// target's value as if it killed. judged43 aimed a 2/2 Army's 2 at
// Aurora Phoenix 5/3 over Xorn 3/2, and at Goldspan Dragon 4/4 over
// Audacious Infiltrator 3/1.
//
// With Config.AmassedArmyDamagePicks, a pick of a creature for the bot's
// own amass spell, from that spell in its graveyard with no row of its
// own to declare the clause, is priced as damage equal to the power of
// the bot's biggest Army (the Army is on the battlefield as the target
// is chosen, CR 603.12's reflexive trigger), through pricedTargetsValue:
// a creature it kills is removal, one it can't is a chip, and the chips
// are ordered by a hundredth of the old price.

// amassedArmyDamage is the damage a pick of the bot's own amass spell's
// reflexive trigger deals; ok is false when ch is not such a pick.
func (st *state) amassedArmyDamage(cfg Config, ch *protocol.PendingChoiceView) (*protocol.CardView, int, bool) {
	if !cfg.AmassedArmyDamagePicks || ch == nil || ch.PickTarget == nil || ch.SharedTargetKey != "" {
		return nil, 0, false
	}
	if !strings.Contains(strings.ToLower(ch.Reason), "target creature") {
		return nil, 0, false
	}
	src := st.graveyard[ch.Source]
	if src == nil || src.Owner != st.me || src.Purpose == nil || src.Purpose.Amass <= 0 || len(src.AbilityRows) > 0 {
		return nil, 0, false
	}
	if !isType(src, "instant") && !isType(src, "sorcery") {
		return nil, 0, false
	}
	x := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && isCreature(c) && hasSubtypeWord(c, "army") {
			x = max(x, c.Power)
		}
	}
	return src, x, true
}

// armyDamagePickValue prices such a pick as x damage to each target.
func (p *Policy) armyDamagePickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	src, x, ok := st.amassedArmyDamage(p.cfg, ch)
	if !ok || len(targets) == 0 {
		return 0, false
	}
	if x <= 0 {
		return 0, true
	}
	entry := &protocol.TargetPurposeView{Damage: x}
	v, _ := p.pricedTargetsValue(st, targets, func(targetRef) *protocol.TargetPurposeView { return entry }, nil, src)
	// Where nothing dies the picks tie, so a hundredth of the target's
	// old price breaks it (judged-1b7d4b2c-1857-s2: not Ludevic, whose
	// ward taxes the trigger); a kill is worth far more than that.
	return v + armyChipShare*st.targetsValue(p.cfg, targets), true
}

// armyChipShare is the share of targetsValue that orders the picks a
// reflexive Army hit does not kill.
const armyChipShare = 0.01
