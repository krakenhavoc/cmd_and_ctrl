package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// pending_answers.go is #9690's Config.ReadsPendingAnswers: two answers
// already on the stack that the bot spent a card on top of. Both were seen
// between teammates at a Two-Headed Giant table.
//
//   - A return to hand at a TOKEN. The token ceases to exist there, so
//     stackHarmTo (stack_doom.go) counts it as removed. A spell that
//     declares `remove` was counted already; a trigger that only declares
//     the bounce, and a bounce that is one mode of a trigger or a spell,
//     were not. In seed 12012400, round 8, Hullbreaker Horror's trigger was
//     returning a Frog Lizard token and the teammate cast Putrefy at it. A
//     nontoken permanent comes back and is not counted.
//   - A teammate's AURA. A bounce or a flicker at the permanent the Aura
//     spell targets resolves first and leaves the Aura with nothing to
//     enchant, so the pick loses what the Aura would have done: in seed
//     12012206, round 11, Ephara's Dispersal at the Oblivion Sower a
//     teammate's Darksteel Mutation was turning into a 0/1.
//
// An Aura is priced as the bot prices casting it at an opponent's
// permanent, as that permanent removed (auraHostPrice), so a bounce there
// is worth its own price less that one and rarely anything. An Aura that
// declares nothing is read as a harmful one, as ward_agrees.go does: a
// teammate aimed it at the other team. The wire has no size for an Aura's
// harm, so a teammate's Weakness keeps the bounce away as Pacifism does.
//
// One bounce is worth more than the Aura and keeps its price: at an attacker
// of a combat that kills the bot's team, since most of these Auras leave an
// attacker attacking.

// pickStatement is the declared purpose of the statement pick ref of stack
// item it belongs to: its chosen mode's, else the whole item's. Nil when
// nothing declares one.
func (st *state) pickStatement(it *protocol.StackItemView, ref protocol.TargetRefView) *protocol.PurposeView {
	chosen := func(modes *protocol.ModeSpecView) *protocol.PurposeView {
		if ref.Mode < 0 || ref.Mode >= len(it.Modes) {
			return nil
		}
		if m := it.Modes[ref.Mode]; m >= 0 && m < len(modes.Options) {
			return modes.Options[m].Purpose
		}
		return nil
	}
	switch it.Kind {
	case "spell":
		card := st.stack[it.SourceCardID]
		if card == nil {
			return nil
		}
		if card.Modes != nil && len(it.Modes) > 0 {
			return chosen(card.Modes)
		}
		if ps := stackItemPurposes(card, it); len(ps) == 1 {
			return ps[0]
		}
	case "activated":
		if _, row := st.stackItemRow(it); row != nil && row.Modes != nil && len(it.Modes) > 0 {
			return chosen(row.Modes)
		}
		return st.stackItemPurpose(it)
	case "triggered":
		if len(it.Modes) > 0 {
			if ref.Mode >= 0 && ref.Mode < len(it.ModePurposes) {
				return it.ModePurposes[ref.Mode]
			}
			return nil
		}
		if src := st.bf[it.SourceCardID]; src != nil {
			if r := triggeredRowOf(src, it); r != nil {
				return r.Purpose
			}
		}
	}
	return nil
}

// bouncesToken reports whether stack item it returns c, a token it targets,
// to its owner's hand (Config.ReadsPendingAnswers).
func (st *state) bouncesToken(it *protocol.StackItemView, c *protocol.CardView) bool {
	if !st.readsPendingAnswers || !c.IsToken {
		return false
	}
	for _, ref := range it.Targets {
		if ref.ID != c.InstanceID {
			continue
		}
		if pv := st.pickStatement(it, ref); pv != nil && pv.RemovesByBounce && plainPick(entryAt(pv, ref.Slot)) {
			return true
		}
	}
	return false
}

// mateAuraWorth is what a bounce or a flicker of opposing permanent c undoes:
// the price of c removed when a teammate's harmful Aura spell on the stack
// targets it, else 0.
func (st *state) mateAuraWorth(cfg Config, c *protocol.CardView) float64 {
	if !cfg.ReadsPendingAnswers || len(st.mates) == 0 || c == nil || c.Controller == st.me || st.mateCard(c) {
		return 0
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Kind != "spell" || !st.mate(it.Controller) || !targetsID(it, c.InstanceID) {
			continue
		}
		card := st.stack[it.SourceCardID]
		if card == nil || !hasSubtypeWord(card, "aura") || auraPurposeOf(card) == auraBenefit {
			continue
		}
		if st.atUs(c.AttackingTarget) && st.combatKills(nil, 0) {
			return 0
		}
		was := st.bounced
		st.bounced = nil
		defer func() { st.bounced = was }()
		return max(st.cardTargetValue(cfg, c.InstanceID), 0)
	}
	return 0
}
