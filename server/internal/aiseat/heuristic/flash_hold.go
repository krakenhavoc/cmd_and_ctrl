package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// flash_hold.go is Config.HoldFlashCreatures: a creature with flash, or
// an instant that makes creature tokens, waits for the opponents' turns.
//
// In 48 all-heuristic games (curated tables A–C and wide table D) the bot
// cast 37 flash permanents, and 34 of them in its own turn, 30 in an
// empty main phase: Archivist of Oghma, Cathar Commando, Valley
// Floodcaller, Faerie Mastermind, Wan Shi Tong, Hullbreaker Horror.
// Secure the Wastes went the same way. A flash creature was never cast
// as a blocker. The turn plan holds only ramp and draw instants (ADR 0136
// §5's held-instants amendment), so a lone flash creature was cast
// whenever it cleared the bar.
//
// Cast in the bot's own main phase, such a creature is summoning sick:
// it cannot attack before the bot's next turn either way. Mana left
// untapped is still there in the end step before the bot's turn (CR
// 502.3), and a creature cast then has been under the bot's control
// continuously since that turn began (CR 302.6), so it attacks just the
// same. Waiting costs nothing and gains three things: the mana stays open
// for a counterspell, held removal or a shield; the creature dodges a
// sorcery-speed wipe or removal in the opponents' turns; and it can be
// flashed in as a blocker the attacker did not see.
//
// So with Config.HoldFlashCreatures:
//
//   - in the bot's own main phase, a decision whose only cast this turn
//     is such a card passes instead, and in a turn plan of several casts
//     the card is a held member, its mana kept (plan.go, ADR 0136 §5);
//   - in every other instant-speed window it is held like held removal
//     (hold_removal.go), except the end step before the bot's turn
//     (ADR 0126 §5's leftover window, where it is cast) and a declare
//     attackers step in which an opponent attacks the bot or one of its
//     permanents (where a creature is flashed in to block). An
//     opponent's spell on the stack is no reason to cast it: a creature
//     answers nothing there and may be cast into a wipe.
//
// A creature with haste is not held in the bot's own turn before its
// attack, since cast now it can attack. A cast with a cost beyond mana
// and the card, a target, or the "flash, but sacrificed at cleanup"
// rider (flash_sacrifice.go) is not held either.

// isFlashHold reports whether m casts a card held for the opponents'
// turns (see the file comment).
func (p *Policy) isFlashHold(st *state, m legal.Move) (*protocol.CardView, bool) {
	if m.Kind != legal.KindCast || !planEligible(m) {
		return nil, false
	}
	cp := decode[castParams](m.Params)
	if cp.FromZone != "" && cp.FromZone != "hand" {
		return nil, false
	}
	card := st.castCard(cp)
	if card == nil || (len(spellTargets(card, cp)) > 0 && !st.playerTargetTokens(card, cp)) || printsFlashSacrifice(card) {
		return nil, false
	}
	switch {
	case isCreature(card) && hasKeyword(card, "flash"):
		return card, true
	case st.playerTargetTokens(card, cp):
		// #10117 (flash_hold_player_targets.go): Call the Coppercoats.
		return card, true
	case isType(card, "instant") && !isPermanentSpell(card):
		ps := castPurpose(card, cp)
		makesTokens := ps.creatureTokens > 0 || p.holdsXTokenInstant(ps)
		if makesTokens && !ps.drawsAny() && ps.lands == 0 && len(ps.sweeps) == 0 {
			return card, true
		}
	}
	return nil, false
}

// holdsFlash reports whether m is a flash creature or an instant token
// maker held in an instant-speed window (see the file comment).
func (p *Policy) holdsFlash(st *state, m legal.Move) bool {
	if !p.cfg.HoldFlashCreatures || st.sorcerySpeed || st.beforeMyUntap || st.beforeMyMain {
		return false
	}
	if p.turnGrantEnds(st, m) || p.timingLockVoidsHold(st, m) {
		// #8253 (turn_grant_hold.go): its grant ends first. #10268
		// (timing_lock_hold.go): or an opponent's Teferi shuts the window.
		return false
	}
	card, ok := p.isFlashHold(st, m)
	if !ok || p.discardedAtCleanup(st, m) {
		// #6969 (cleanup_release.go): not held into a cleanup discard.
		return false
	}
	if p.flashSearchValue(st, m) > 0 {
		// #6696 (flash_before_search.go): it sees the search on the stack.
		return false
	}
	if p.flashShieldSaves(st, m) || p.flashShieldPrevents(st, m) > 0 {
		// #7116 (commander_shield.go): it is what the hold was for.
		// #10373: so is a hit that doesn't kill but costs its mana value.
		return false
	}
	if p.firesOnSecondDraws(st, m) {
		// #7974 (flash_second_draw.go): each opponent's draw step pays it.
		return false
	}
	if p.flashCombatDiscount(st, m, card) {
		// #8218 (flash_combat_discount.go): no later window offers it.
		return false
	}
	if !st.myTurn && st.step == "declare_attackers" && st.attackedNow() && p.flashReleasedByAttack(st, p.heldCastBody(card, m)) {
		return false
	}
	if st.myTurn && attackAhead(st.step) && hasKeyword(card, "haste") {
		return false
	}
	return true
}

// planHoldsFlash reports whether a plan candidate is a flash creature or
// an instant token maker that the plan holds for the end step before the
// bot's turn (Config.HoldFlashCreatures).
func (p *Policy) planHoldsFlash(st *state, m legal.Move) bool {
	if !p.cfg.HoldFlashCreatures {
		return false
	}
	card, ok := p.isFlashHold(st, m)
	return ok && !(attackAhead(st.step) && hasKeyword(card, "haste"))
}

// flashToEndStep is the main-phase half: when the decision d, the line's
// only cast this turn, is a held flash card, it returns a pass.
func (p *Policy) flashToEndStep(st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, bool) {
	if !p.cfg.HoldFlashCreatures || !st.sorcerySpeed || d.Index < 0 || d.Index >= len(moves) {
		return d, false
	}
	for _, pm := range plan {
		if !pm.Held && pm.Index != d.Index {
			return d, false
		}
	}
	m := moves[d.Index]
	if !p.planHoldsFlash(st, m) || p.castLosesMana(st, m) {
		return d, false
	}
	pass := passOrDecline(moves)
	if pass < 0 {
		return d, false
	}
	return aiseat.Decision{Index: pass, Reason: fmt.Sprintf("hold for an opponent's turn: %s (%s)", m.Label, d.Reason)}, true
}

// attackedNow reports whether an opponent's creature is attacking the
// bot or a permanent it controls or protects.
func (st *state) attackedNow() bool {
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.Controller == st.me || a.AttackingTarget == "" {
			continue
		}
		if st.atUs(a.AttackingTarget) {
			return true
		}
		if t := st.bf[a.AttackingTarget]; t != nil && (t.Controller == st.me || t.ProtectorPlayer == st.me) {
			return true
		}
	}
	return false
}
