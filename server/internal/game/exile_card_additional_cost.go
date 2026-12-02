package game

import "github.com/google/uuid"

// exile_card_additional_cost.go — #3536: "As an additional cost to cast
// this spell, exile six cards from your graveyard" (Abhorrent Oculus), per
// ADR 0189 §2.
//
// The clause is the activated-ability component, ExileCost, on the
// MANDATORY slot of a cast (AdditionalCost.ExileCards), so the candidate
// walk (ExileCostOptionsForEffect), the validator
// (validateExileCardsCostLocked) and the payer (payExileCardsCostLocked)
// are the activation's own and the two surfaces cannot disagree about who
// may pay (#544). What a cast adds is only where the picks ride and when
// they are paid:
//
//   - The caster names them on CastSpellParams.ExileIDs, the name an
//     activation already uses (`exile_ids`).
//   - They are paid with the spell already on the stack (CR 601.2a before
//     601.2h), beside the sacrifices, so a "whenever a card leaves your
//     graveyard" watcher lands above the spell, and a countered spell does
//     not hand them back.
//   - They are recorded on PaidCost.Exiled, which Context.Exiled reads at
//     resolution, and which a CR 707.10 copy keeps.
//   - The spell itself is never a candidate: the walk and the validator
//     exclude the cast card, which is what keeps Skaab Ruinator, cast from
//     its own graveyard, from paying with itself.
//
// The cost is charged under every alternative cost and every "without
// paying its mana cost" (the Oculus ruling, 2024-09-20): it lives on the
// additional-cost slot, which neither replaces.

// planExileCards is the exile-N-cards component the announced plan
// demands, or nil. effects.Register allows one clause per cast: the
// mandatory slot's, an optional collect evidence, or a squad cost's
// (#6084, Ruthless Radrat's "Squad—Exile four cards from your
// graveyard"). A squad cost may be paid any number of times, and each
// payment exiles its own N, so the plan's clause is the one clause with
// N summed over the payments, as planTapOthers sums a replicate's taps.
// The cards ride one exile_ids list either way.
func planExileCards(plan []costPayment) *ExileCost {
	var found *ExileCost
	count := 0
	for _, pay := range plan {
		ec := pay.cost.ExileCards
		if ec == nil {
			continue
		}
		if found == nil {
			found = ec
		}
		count += ec.N
	}
	if found == nil || count == found.N {
		return found
	}
	sum := *found
	sum.N = count
	return &sum
}

// CastExileCardsCost is the graveyard exile clause one announcement pays
// (planExileCards over its plan): nil when it pays none, the summed
// clause for a squad cost paid more than once (#6084). The bot enumerator
// reads it, so its payment names exactly the count CastSpell checks.
func CastExileCardsCost(mandatory *AdditionalCost, optional []AdditionalCost, chosen []int) *ExileCost {
	return planExileCards(castCostPayments(mandatory, optional, chosen))
}

// validateCastExileCardsLocked checks the cards named to pay the plan's
// exile-N-cards cost without moving anything: none when the plan has no
// such component, else the activation validator's rules (exactly N, each
// once, in the caster's own graveyard, matching the clause, none of them
// the spell). `alsoSpent` is every card another component of the same cast
// spends — one card pays one component (CR 118.3).
//
// #1948: an "exile X cards" clause demands exactly the announced X
// (ExileCost.Count), and an X above what the graveyard can pay is
// refused before anything is named (CR 118.3) — the ceiling the view
// and the enumerator read, so the three agree. X = 0 names nothing.
//
// #5240: a target-sized collect evidence clause ("collect evidence X,
// where X is the total mana value of the permanents this spell targets")
// is checked against the floor `targets` fix (CR 601.2c chooses them, CR
// 601.2f determines the cost from them): cards whose total mana value is
// that floor or more, none when it is 0.
//
// Caller must hold g.mu.
func (g *Game) validateCastExileCardsLocked(playerID, castID uuid.UUID, plan []costPayment, ids, alsoSpent []uuid.UUID, xValue int, targets []TargetRef) error {
	ec := planExileCards(plan)
	if ec.IsCollectEvidenceFromTargets() {
		ec = CollectEvidenceCost(g.CollectEvidenceTargetsFloorForEffect(targets), ec.Label)
	}
	if ec != nil && ec.CountFromX {
		if xValue > g.ExileCardsXCeilingForEffect(playerID, castID, ec) {
			return ErrInvalidParam
		}
		if xValue <= 0 {
			if len(ids) > 0 {
				return ErrInvalidParam
			}
			return nil
		}
		fixed := *ec
		fixed.N = xValue
		fixed.CountFromX = false
		ec = &fixed
	}
	_, err := g.validateExileCardsCostLocked(playerID, castID, ec, ids, alsoSpent)
	return err
}

// ExileCardsXCeilingForEffect is the largest X an "exile X cards from
// your graveyard" cost lets `playerID` announce for the spell `castID`
// right now: the number of cards the clause's own walk offers (CR 118.3,
// a cost can't be paid with cards you don't have). Zero for a clause
// that is not an X form. ONE walk, read by the validator above, the
// view's `exile_cost_x_max` and the bot enumerator, so they cannot
// disagree about the cap (#544).
//
// Caller must hold g.mu (read or write).
func (g *Game) ExileCardsXCeilingForEffect(playerID, castID uuid.UUID, ec *ExileCost) int {
	if ec == nil || !ec.CountFromX {
		return 0
	}
	return len(g.ExileCostOptionsForEffect(playerID, castID, ec))
}

// paidWithExiledCards folds the cards the additional cost exiles into the
// record that lands on the stack item.
func paidWithExiledCards(paid PaidCost, ids []uuid.UUID) PaidCost {
	if len(ids) == 0 {
		return paid
	}
	paid.Exiled = append(paid.Exiled, ids...)
	return paid
}

// castExileAlsoSpent is every card another component of this cast spends,
// which the exile-cards cost may not also name (CR 118.3): the hand
// discards, the alternative cost's pitched or escaped cards, and delve's
// graveyard exiles.
func castExileAlsoSpent(params CastSpellParams) []uuid.UUID {
	out := append([]uuid.UUID(nil), params.DiscardIDs...)
	out = append(out, params.AltCostIDs...)
	return append(out, params.DelveIDs...)
}
