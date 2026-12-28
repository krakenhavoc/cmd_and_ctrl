package legal

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// offer_hand_x.go is Options.OfferX for an activation from the hand that
// discards its own card and has {X} in its cost (#8753): Webstrike Elite's
// "Cycling {X}{G}{G}".
//
// The row itself targets nothing, so the enumerator announces the largest X
// the mana pays and says the rest are open (Move.Value). What X buys is the
// cycle trigger's business, and there the largest is often the wrong one:
// "destroy up to one target artifact or enchantment with mana value X"
// wants exactly the artifact's. A policy that names no X keeps the one move.

// offerHandRowXs adds, after the move just made for hand row ab of source,
// the same activation at each other X the policy names inside its open
// range, and returns what is left of budget. Every one is paid from the
// same excluded set, checked again because restricted mana can pay for a
// larger X and not a smaller (#4694).
func (e *enumerator) offerHandRowXs(source *game.Card, zone game.ZoneKind, ab game.ActivatedAbilityShape, pay abilityManaPayment, made Move, x, budget int) int {
	if e.opts.OfferX == nil || zone != game.ZoneHand || !ab.Cost.DiscardSelf || ab.Cost.XSlots() == 0 ||
		made.Value == nil || made.Value.Min == nil || made.Value.Max == nil {
		return budget
	}
	seen := map[int]bool{x: true}
	for _, want := range e.opts.OfferX(source.InstanceID, *made.Value.Min, *made.Value.Max) {
		if want < *made.Value.Min || want > *made.Value.Max || seen[want] {
			continue
		}
		seen[want] = true
		if !e.payableExcluding(pay.mana, want, pay.phyrexianLife, e.abilitySpend(source), pay.excluded) {
			continue
		}
		if budget <= 0 {
			e.budgetSpent()
			break
		}
		budget--
		var params activateParams
		if err := json.Unmarshal(made.Params, &params); err != nil {
			panic(fmt.Sprintf("legal: unmarshal params: %v", err))
		}
		params.XValue = want
		m := made
		m.Params = mustJSON(params)
		m.Label = strings.Replace(made.Label, forX(x), forX(want), 1)
		if x <= 0 {
			m.Label += forX(want)
		}
		e.add(m)
	}
	return budget
}

// forX is how an activation's label names its announced X; X = 0 is not
// named.
func forX(x int) string {
	if x <= 0 {
		return ""
	}
	return fmt.Sprintf(" for X=%d", x)
}
