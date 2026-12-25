package legal

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cast_answers.go — #2877, ADR 0142's amendment of 2026-10-30: the
// reader for what a SPELL answers. ADR 0142 §2 defined Purpose.Answers
// for a spell, a mode and an alternative cost and refused it there until
// the owner decided how a castable instant declared `value` (Opt,
// Brainstorm) should be classed. The owner chose option (a) on
// 2026-10-30: by default it does not stop smart autopass on an
// opponent's stack item, and a setting turns the stop back on. Combat
// and an opponent's end step are unchanged; they are the windows a
// value instant is cast in.
//
// The server says what the announcement answers; the client decides
// when that stops (ADR 0009). So the one output is Move.ValueOnly, set
// on a cast whose announcement is declared to answer nothing. Every
// other cast keeps today's meaning, an instant that stops you, and that
// includes a cast that declares nothing (ADR 0142 owner answer 3, ADR
// 0009 §3: a stop over a missed window).

// castAnswersOf is what one cast announcement declares it answers: the
// card's own declaration (`own`, game.CardPurposeOfPtr's Answers for
// the face being cast), a chosen mode's in place of the card's for that
// mode, or the alternative cost's when the cost declares one. Zero
// is "not declared", and any part of the announcement that declares
// nothing makes the whole of it undeclared:
//
//   - a mode that declares nothing is covered by the card's declaration,
//     and with none there it is undeclared;
//   - an alternative cost that declares answers names what the spell
//     does for that cost (overload turns Cyclonic Rift into a sweep). One
//     that declares nothing leaves the card's own effect, unless it says
//     the spell is something else for that cost: a purpose of its own
//     with no answers, "target" made "each" (overload), a clause list of
//     its own, a face-down cast or a bestowed Aura;
//   - a fused split spell's purpose is both halves' (game's plus), and an
//     undeclared half leaves the fused spell undeclared.
//
// A kicker adds nothing here. A card whose kicked effect answers
// something declares the union on the card (ADR 0142 sweep ruling 4),
// and effects.Register refuses Answers inside Purpose.Kicked.
func castAnswersOf(own game.Answers, modeSpec *game.ModeSpec, modes []int, offer *game.AlternativeCost) game.Answers {
	if offer != nil {
		if a := offer.Purpose.Answers; a != 0 {
			return a
		}
		if offerChangesTheSpell(offer) {
			return 0
		}
	}
	if modeSpec == nil || len(modes) == 0 {
		return own
	}
	var out game.Answers
	for _, i := range modes {
		a := own
		if i >= 0 && i < len(modeSpec.Options) {
			if m := modeSpec.Options[i].Purpose.Answers; m != 0 {
				a = m
			}
		}
		if a == 0 {
			return 0
		}
		out |= a
	}
	return out
}

// castDraws reports whether one cast announcement draws its controller
// cards (#6965): the declared Purpose's Draws, DrawsIsX, DrawsCounted
// or EachPlayerDrawsX, read where castAnswersOf reads the answers: the
// alternative cost's purpose when it changes the spell, else each chosen
// mode's (the card's own for a mode that declares nothing), else the
// card's own.
func castDraws(own game.Purpose, modeSpec *game.ModeSpec, modes []int, offer *game.AlternativeCost) bool {
	if offer != nil && offerChangesTheSpell(offer) {
		return purposeDraws(offer.Purpose)
	}
	if modeSpec == nil || len(modes) == 0 {
		return purposeDraws(own)
	}
	for _, i := range modes {
		p := own
		if i >= 0 && i < len(modeSpec.Options) && !modeSpec.Options[i].Purpose.IsZero() {
			p = modeSpec.Options[i].Purpose
		}
		if purposeDraws(p) {
			return true
		}
	}
	return false
}

// castPreventsCombatOnly reports whether every prevention a cast's
// announcement declares is of combat damage alone (#7251): each purpose
// that speaks for it (castDraws's choice of the offer's, the card's or
// the chosen modes') and declares `prevent` also declares
// PreventsCombatDamageOnly, and one of them does.
func castPreventsCombatOnly(own game.Purpose, modeSpec *game.ModeSpec, modes []int, offer *game.AlternativeCost) bool {
	return castEveryDeclaring(game.AnswerPrevent, own, modeSpec, modes, offer, func(p game.Purpose) bool { return p.PreventsCombatDamageOnly })
}

// castBlockersFromCombat reports whether every creature token a cast's
// announcement declares (`makes_blocker`) is counted by a combat
// (BlockersFromCombat, #8052), as castPreventsCombatOnly reads
// `prevent`.
func castBlockersFromCombat(own game.Purpose, modeSpec *game.ModeSpec, modes []int, offer *game.AlternativeCost) bool {
	return castEveryDeclaring(game.AnswerMakesBlocker, own, modeSpec, modes, offer, func(p game.Purpose) bool { return p.BlockersFromCombat })
}

// castPreventsYouOnly is castPreventsCombatOnly for damage dealt to the
// caster alone (PreventsOnlyDamageToYou, #7313).
func castPreventsYouOnly(own game.Purpose, modeSpec *game.ModeSpec, modes []int, offer *game.AlternativeCost) bool {
	return castEveryDeclaring(game.AnswerPrevent, own, modeSpec, modes, offer, func(p game.Purpose) bool { return p.PreventsOnlyDamageToYou })
}

// castExtraCombatGrant reports whether every combat grant a cast's
// announcement declares comes with an additional combat phase (Take the
// Bait, #7705).
func castExtraCombatGrant(own game.Purpose, modeSpec *game.ModeSpec, modes []int, offer *game.AlternativeCost) bool {
	return castEveryDeclaring(game.AnswerCombatGrant, own, modeSpec, modes, offer, func(p game.Purpose) bool { return p.ExtraCombat > 0 })
}

// castEveryDeclaring reports whether a cast's announcement declares
// `kind` and `narrow` holds for every purpose that declares it.
func castEveryDeclaring(kind game.Answers, own game.Purpose, modeSpec *game.ModeSpec, modes []int, offer *game.AlternativeCost, narrow func(game.Purpose) bool) bool {
	var ps []game.Purpose
	switch {
	case offer != nil && offerChangesTheSpell(offer):
		ps = []game.Purpose{offer.Purpose}
	case modeSpec == nil || len(modes) == 0:
		ps = []game.Purpose{own}
	default:
		for _, i := range modes {
			p := own
			if i >= 0 && i < len(modeSpec.Options) && !modeSpec.Options[i].Purpose.IsZero() {
				p = modeSpec.Options[i].Purpose
			}
			ps = append(ps, p)
		}
	}
	declared := false
	for _, p := range ps {
		if !p.Answers.Has(kind) {
			continue
		}
		if !narrow(p) {
			return false
		}
		declared = true
	}
	return declared
}

// castManaOnly reports whether one cast announcement does nothing but add
// mana (Purpose.ManaOnly, #7417): the card says so, and the alternative
// cost doesn't make it another spell.
func castManaOnly(own game.Purpose, offer *game.AlternativeCost) bool {
	return own.ManaOnly && (offer == nil || !offerChangesTheSpell(offer))
}

// purposeDraws is whether a declared purpose draws its controller cards.
func purposeDraws(p game.Purpose) bool {
	return p.Draws > 0 || p.DrawsIsX || p.DrawsCounted != "" || p.EachPlayerDrawsX
}

// offerChangesTheSpell reports whether casting for this alternative cost
// makes the spell something other than the card's own effect, so the
// card's declaration does not speak for it.
func offerChangesTheSpell(offer *game.AlternativeCost) bool {
	return !offer.Purpose.IsZero() || offer.ClearsTargets || offer.Targets != nil ||
		offer.FaceDown != nil || offer.Bestow
}

// castValueOnly is Move.ValueOnly for one cast announcement: its
// declaration is exactly `value` (castAnswersOf), it targets nothing on
// the stack (a move that does is a counter to every reader), and its
// costs give up no creature. The last is read from the announcement,
// not the declaration, like ADR 0142 owner answer 4: sacrificing,
// exiling or returning a creature as a cost (Altar's Reap, Deadly
// Dispute, an evoke-style return) saves it from whatever is on the
// stack, so that cast is a sacrifice outlet whatever the card declares.
// effects.Register refuses `value` beside such a printed cost; this
// catches the rest (an alternative cost, a choice of what to give up).
func castValueOnly(g *game.Game, answers game.Answers, targetsStack bool, costIDs ...[]uuid.UUID) bool {
	return answers == game.AnswerValue && !targetsStack && !givesUpCreature(g, costIDs...)
}

// givesUpCreature reports whether any of a cast's cost picks (the
// creatures it sacrifices, exiles or returns) is a creature on the
// battlefield: that cast is a sacrifice outlet whatever it declares.
func givesUpCreature(g *game.Game, costIDs ...[]uuid.UUID) bool {
	for _, ids := range costIDs {
		for _, id := range ids {
			if c := battlefieldCardByID(g, id); c != nil && c.IsCreature() {
				return true
			}
		}
	}
	return false
}

// AdditionalCostAnswers is what a spell's additional cost alone answers,
// as CostAnswers is for an activated ability's: sacrificing or exiling a
// creature you control is a sacrifice outlet (Altar's Reap, Deadly
// Dispute; "sacrifice a land" or "a Food" is a price, not an answer). An
// either/or cost answers what any branch does. effects.Register reads
// it: a spell whose printed cost is an outlet may not declare `value`.
func AdditionalCostAnswers(c *game.AdditionalCost) game.Answers {
	if c == nil {
		return 0
	}
	var a game.Answers
	// #5247: and so is returning one to hand (Fear of Isolation's "a
	// permanent you control"), as an alternative cost's return is.
	if sacrificeInteracts(c.Sacrifice) || exileCostInteracts(c.ExilePermanents) || returnCostInteracts(c.ReturnToHand) {
		a |= game.AnswerSacOutlet
	}
	for i := range c.Either {
		a |= AdditionalCostAnswers(&c.Either[i])
	}
	return a
}

// returnCostInteracts: returning a creature (or any permanent) you control
// as a cost saves it from what is on the stack; returning a land does not.
func returnCostInteracts(c *game.ReturnToHandCost) bool {
	return !c.Empty() && sacrificeInteracts(c.Filter)
}

// AlternativeCostAnswers is the same question for an alternative cost:
// sacrificing or returning a creature you control instead of paying
// (CR 118.9) is an outlet.
func AlternativeCostAnswers(c *game.AlternativeCost) game.Answers {
	if c == nil {
		return 0
	}
	if sacrificeInteracts(c.Sacrifice) || sacrificeInteracts(c.ReturnToHand) {
		return game.AnswerSacOutlet
	}
	return 0
}
