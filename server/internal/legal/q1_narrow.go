package legal

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// q1_narrow.go is ADR 0009's amendment of 2026-12-29: the owner's option
// (b) on #10010 and on #10011, two narrowings of the amendment's Q1
// windows.
//
// #10010: a move whose only declared answer is `remove` keeps no verdict
// (Q1) in every window but one. Under an opponent's triggered or
// activated ability that does nothing to the seat it is false
// (oppAbilityIdle). Removing an ability's source doesn't stop the ability
// (CR 113.7a), and the seat gets priority again once it resolves (CR
// 117.3b), so the removal is as good in the window after. An ability
// reaches the seat when it targets the seat, a permanent the seat
// controls or one of the seat's spells or abilities, when it declares a
// sweep or an edict that reaches the seat (abilityReaches), or when it
// deals damage to or drains each opponent, or each player
// (abilityHarmsEachOpponent). Spells, end steps and combats keep the Q1
// windows: an opponent's spell on top of the stack, a combat that
// involves the seat, or the cleanup step (CR 514.3a: no window comes
// back there) keeps the verdict off. Since #10092 an opponent's spell
// lower down does not, when only opponents' abilities sit above it. Since
// #10094 a move that declares `remove` with other kinds is judged by
// those kinds there, and since #10095 a removal aimed at a permanent an
// opponent's ability equips or protects stops (readQ1Narrow).
//
// #10011: a move whose only answer is a cast ban (Purpose.CastBan:
// Silence, Ranger-Captain of Eos's sacrifice) matches `restrict` at an
// opponent's upkeep, as before, and under a spell an opponent controls on
// that opponent's own turn, where the ban stops the rest of the turn. A
// ban stops only spells cast after it (CR 601.3), so under a spell cast
// on another player's turn it no longer matches (castBanNow).

// readQ1Narrow sets oppAbilityIdle, contested and castBanNow. readCombat
// has run.
//
// #10092 (the owner's option (b) of 2026-12-29): an opponent's spell
// lower on the stack no longer keeps Q1 when every item above the
// topmost such spell is an opponent's ability that doesn't reach the
// seat, as a cast trigger always sits above the spell that set it off
// (City of Brass, Sai, Rhystic Study). The spell's own window, once the
// abilities have resolved (CR 117.3b), stays a stop.
//
// #10095 (the owner's "make it smart" of 2026-12-29): under such an
// ability, the permanents an opponent's ability targets that its
// controller controls (Swiftfoot Boots' or Lightning Greaves' equip,
// Mother of Runes' protection) are contested. A removal aimed at one
// keeps its stop (removeTargetVerdict): once the equip or the grant
// resolves, the permanent may have hexproof, shroud or protection, and
// the window under the ability is the last one (CR 702.11b, 702.18a).
func (w *answerWindow) readQ1Narrow(g *game.Game, seat uuid.UUID) {
	entries := stackEntries(g)
	active := g.Turn.ActiveSeat >= 0 && g.Turn.ActiveSeat < len(g.Seats) && g.Seats[g.Turn.ActiveSeat] != nil
	var activeID uuid.UUID
	if active {
		activeID = g.Seats[g.Turn.ActiveSeat].ID
	}
	w.castBanNow = g.Turn.Step == game.StepUpkeep && !w.active
	oppSpell, unplaced := false, false
	var spellSeq uint64
	for _, e := range entries {
		if e.controller == seat || !e.spell() || (e.item != nil && e.item.EndsOnlyExpiredGoads()) {
			continue
		}
		oppSpell = true
		if active && e.controller == activeID {
			w.castBanNow = true
		}
		if e.item == nil {
			// A spell with no metadata can't be placed on the stack: Q1.
			unplaced = true
		} else if e.item.Seq > spellSeq {
			spellSeq = e.item.Seq
		}
	}
	if unplaced || g.Turn.Step == game.StepCleanup || combatInvolves(g, seat) {
		return
	}
	top, ok := stackTop(entries)
	if !ok || top.controller == seat || top.spell() {
		return
	}
	for _, e := range entries {
		if e.item == nil || e.item.EndsOnlyExpiredGoads() {
			continue
		}
		if oppSpell && e.item.Seq > spellSeq && (e.controller == seat || e.spell()) {
			// #10092: only opponents' abilities above the spell.
			return
		}
		if e.controller == seat || e.spell() {
			continue
		}
		if abilityReachesSeat(g, seat, e) {
			return
		}
	}
	w.oppAbilityIdle = true
	for _, e := range entries {
		if e.controller == seat || e.spell() || e.item == nil || e.item.EndsOnlyExpiredGoads() {
			continue
		}
		for _, r := range e.item.Targets {
			if r.Kind != game.TargetCard {
				continue
			}
			if c := battlefieldCardByID(g, r.ID); c != nil && c.Controller == e.controller {
				if w.contested == nil {
					w.contested = map[uuid.UUID]bool{}
				}
				w.contested[r.ID] = true
			}
		}
	}
}

// stackTop is the stack's top entry, the one with the highest Seq (CR
// 405.2). false when the stack is empty, or two entries share the top Seq
// (a legacy zero-Seq snapshot), as ownTopTrigger reads it.
func stackTop(entries []stackEntry) (stackEntry, bool) {
	var top *stackEntry
	tied := false
	for i := range entries {
		e := &entries[i]
		if e.item == nil {
			return stackEntry{}, false
		}
		switch {
		case top == nil || e.item.Seq > top.item.Seq:
			top, tied = e, false
		case e.item.Seq == top.item.Seq:
			tied = true
		}
	}
	if top == nil || tied {
		return stackEntry{}, false
	}
	return *top, true
}

// abilityReachesSeat reports whether the opponent's ability `e` does
// something to `seat` (#10010): it targets the seat, a permanent the
// seat controls, or a spell or ability the seat controls, it counters
// one of the seat's items without a target (ward), it declares a sweep
// or an edict that reaches the seat (abilityReaches), or it harms each
// opponent or each player (abilityHarmsEachOpponent). An ability whose
// row can't be read, or whose source is face down, reaches: a stop over a
// missed window (ADR 0009 §3).
func abilityReachesSeat(g *game.Game, seat uuid.UUID, e stackEntry) bool {
	item := e.item
	for _, r := range item.Targets {
		switch r.Kind {
		case game.TargetPlayer:
			if r.ID == seat {
				return true
			}
		case game.TargetCard:
			if c := battlefieldCardByID(g, r.ID); c != nil && c.Controller == seat {
				return true
			}
			if it := g.StackMeta[r.ID]; it != nil && it.Controller == seat {
				return true
			}
		}
	}
	if id, ok := g.CounteredItemForEffect(item); ok {
		if it := g.StackMeta[id]; it != nil && it.Controller == seat {
			return true
		}
	}
	if abilityReaches(g, seat, item) {
		return true
	}
	if src := cardAnywhere(g, item.SourceCardID); src != nil && src.FaceDown {
		return true
	}
	p, ok := item.AbilityPurpose(battlefieldCardByID(g, item.SourceCardID))
	if !ok {
		return true
	}
	return abilityHarmsEachOpponent(seat, item, p)
}

// abilityHarmsEachOpponent reports whether the row declares damage or
// life loss that reaches `seat` without a target: each opponent's or each
// player's (Syr Konrad, Zulaport Cutthroat, Kokusho), a player it doesn't
// target (DamagesUntargetedPlayer), the defending player, or the drawer
// or the enterer it fires on when that could be the seat (Sheoldred, the
// Apocalypse in the seat's draw step).
func abilityHarmsEachOpponent(seat uuid.UUID, item *game.StackItem, p game.Purpose) bool {
	if p.DamageEachOpponent > 0 || p.DamageEachOpponentPower || p.DamageEachOpponentPerType != "" ||
		p.DamageEachOpponentCastMV || p.LoseLifeEachOpponent > 0 || p.LoseLifeEachOpponentCounted != "" ||
		p.LoseLifeEachOpponentX || p.DamagesUntargetedPlayer || p.DamageDefender > 0 ||
		p.DamageDefenderPerType != "" || p.UpkeepDamageEachPlayerGrows > 0 {
		return true
	}
	if p.OnOpponentDiscard != nil && p.OnOpponentDiscard.DamageEachOpponent > 0 {
		return true
	}
	if p.DrawerLosesLife > 0 || p.EntererLosesLife > 0 {
		return item.Trigger == nil || item.Trigger.Event.Actor == uuid.Nil || item.Trigger.Event.Actor == seat
	}
	return false
}

// combatInvolves reports whether a combat involves `seat` (CR 506.3): a
// creature it controls is attacking or blocking, or a creature attacks
// the seat or a permanent it controls or protects.
func combatInvolves(g *game.Game, seat uuid.UUID) bool {
	if g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == seat && (c.AttackingTarget != uuid.Nil || c.BlockingTarget != uuid.Nil) {
			return true
		}
		if c.AttackingTarget == uuid.Nil {
			continue
		}
		if c.AttackingTarget == seat || g.DefendingPlayerForAttackForEffect(c.AttackingTarget) == seat {
			return true
		}
		if t := battlefieldCardByID(g, c.AttackingTarget); t != nil && t.Controller == seat {
			return true
		}
	}
	return false
}

// removeOnlyVerdict is #10010's false for a move that declares `remove`
// and targets no stack object, under an opponent's ability that doesn't
// reach the seat (oppAbilityIdle). A move that declares `remove` with
// other kinds (Yawgmoth, Thran Physician's sac_outlet | remove) is true
// when one of the others matches the window and false when none does
// (#10094, the owner's option (b) of 2026-12-29: ADR 0142 sweep ruling
// 4's union). Every other move keeps verdictMatching's answer.
func (w *answerWindow) removeOnlyVerdict(matched, answers game.Answers, targetsStack bool, self *game.Card) (*bool, bool) {
	if !answers.Has(game.AnswerRemove) || targetsStack || !w.oppAbilityIdle {
		return nil, false
	}
	now := (answers &^ game.AnswerRemove).HasAny(matched) || w.selfSacrificeMatches(self)
	return &now, true
}

// removeTargetVerdict is #10095's stop for a move that declares `remove`
// and is aimed at a permanent an opponent's ability is equipping,
// enchanting or protecting (contested), under such an ability: the
// window may be the last one in which the move can target it. The move
// is enumerated per target, so it is legal and affordable now. Every
// other move keeps v.
func (w *answerWindow) removeTargetVerdict(targets []game.TargetRef, answers game.Answers, targetsStack bool, v *bool) *bool {
	if !w.oppAbilityIdle || len(w.contested) == 0 || targetsStack || !answers.Has(game.AnswerRemove) {
		return v
	}
	for _, r := range targets {
		if r.Kind == game.TargetCard && w.contested[r.ID] {
			now := true
			return &now
		}
	}
	return v
}

// castBanNarrow narrows `restrict` in matched for a move whose only
// answer is a cast ban (#10011): it matches only where castBanNow holds.
func (w *answerWindow) castBanNarrow(matched, answers game.Answers, castBan bool) game.Answers {
	if !castBan || answers != game.AnswerRestrict {
		return matched
	}
	matched &^= game.AnswerRestrict
	if w.castBanNow {
		matched |= game.AnswerRestrict
	}
	return matched
}
