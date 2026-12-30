package game

import "github.com/google/uuid"

// autotap_float_for.go — own-pool (#10161, owner decision of 2026-12-30:
// "yes, float it"). A turn plan of two casts may need one source's mana
// split between them. Seed 14710203: Sol Ring, Arcane Signet, Simic
// Growth Chamber and Command Tower, and the plan Runic Armasaur
// {1}{G}{G} → Vorel of the Hull Clade {1}{G}{U}. Only Command Tower and
// the Signet for {G}{G} and Sol Ring for the {1} keep Vorel castable:
// Sol Ring's second {C} floats (CR 500.4 empties the pool only between
// steps and phases) and pays Vorel's {1} beside the Chamber's {G}{U}. A
// lock (CastSpellParams.LockedSources) leaves a source untapped whole,
// so no lock can say "tap Sol Ring now and keep half of it".
//
// The cast now names the card cast next (CastSpellParams.FloatFor, the
// cast move's `float_for`, legal.Options.FloatSpareFor). The held-card
// judge, which already counts what a plan leaves floating toward a card
// castable this step (heldScore.floatPayable, #7905), then weighs that
// card alone, so the plan that floats the spare for it wins over one
// that leaves other held cards payable instead.
//
// ORDERING ONLY: the judge picks among plans of the same cost from the
// same candidates, a changed plan is carried out on a clone first
// (planFundsLocked), and the floated mana empties at the step's end as
// any other does if the next cast is never made. A FloatFor that names
// no held card (it was cast, or it left the hand) changes nothing.

// onlyFloatFor is `held` cut to the card this payment's cast names to
// float for, or `held` itself when it names none, or none of them.
func (w *autoTapWish) onlyFloatFor(held []heldCard) []heldCard {
	if w == nil || w.spend.floatFor == uuid.Nil {
		return held
	}
	for _, h := range held {
		if h.card == w.spend.floatFor && h.abilitySource == uuid.Nil {
			return []heldCard{h}
		}
	}
	return held
}
