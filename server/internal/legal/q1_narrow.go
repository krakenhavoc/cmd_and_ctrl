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
// windows: an opponent's spell anywhere on the stack, a combat that
// involves the seat, or the cleanup step (CR 514.3a: no window comes
// back there) keeps the verdict off.
//
// #10011: a move whose only answer is a cast ban (Purpose.CastBan:
// Silence, Ranger-Captain of Eos's sacrifice) matches `restrict` at an
// opponent's upkeep, as before, and under a spell an opponent controls on
// that opponent's own turn, where the ban stops the rest of the turn. A
// ban stops only spells cast after it (CR 601.3), so under a spell cast
// on another player's turn it no longer matches (castBanNow).

// readQ1Narrow sets oppAbilityIdle and castBanNow. readCombat has run.
func (w *answerWindow) readQ1Narrow(g *game.Game, seat uuid.UUID) {
	entries := stackEntries(g)
	active := g.Turn.ActiveSeat >= 0 && g.Turn.ActiveSeat < len(g.Seats) && g.Seats[g.Turn.ActiveSeat] != nil
	var activeID uuid.UUID
	if active {
		activeID = g.Seats[g.Turn.ActiveSeat].ID
	}
	w.castBanNow = g.Turn.Step == game.StepUpkeep && !w.active
	oppSpell := false
	for _, e := range entries {
		if e.controller == seat || !e.spell() || (e.item != nil && e.item.EndsOnlyExpiredGoads()) {
			continue
		}
		oppSpell = true
		if active && e.controller == activeID {
			w.castBanNow = true
		}
	}
	if oppSpell || g.Turn.Step == game.StepCleanup || combatInvolves(g, seat) {
		return
	}
	top, ok := stackTop(entries)
	if !ok || top.controller == seat || top.spell() {
		return
	}
	for _, e := range entries {
		if e.controller == seat || e.item == nil || e.item.EndsOnlyExpiredGoads() {
			continue
		}
		if abilityReachesSeat(g, seat, e) {
			return
		}
	}
	w.oppAbilityIdle = true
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

// removeOnlyVerdict is #10010's false for a move whose only declared
// answer is `remove` and that targets no stack object, under an
// opponent's ability that doesn't reach the seat (oppAbilityIdle). Every
// other move keeps verdictMatching's answer.
func (w *answerWindow) removeOnlyVerdict(answers game.Answers, targetsStack bool) (*bool, bool) {
	if answers != game.AnswerRemove || targetsStack || !w.oppAbilityIdle {
		return nil, false
	}
	no := false
	return &no, true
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
