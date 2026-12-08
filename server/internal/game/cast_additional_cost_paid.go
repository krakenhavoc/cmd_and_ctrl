package game

import (
	"reflect"

	"github.com/google/uuid"
)

// cast_additional_cost_paid.go — S9-14 (#6479): "Whenever you pay an
// additional cost while casting a spell" (Spare Changeling).
//
// CR 118.8: "An additional cost is a cost listed in a spell's rules text, or
// applied to a spell or ability from another effect, that its controller
// must pay at the same time they pay the spell's mana cost", and "some
// additional costs are listed in keywords". The cast's payment record
// spreads them over many fields, so this one reader collects them into the
// single fact Event.AdditionalCostPaid on the EventCast:
//
//   - the spell's own mandatory additional cost (AdditionalCost: sacrifice,
//     discard, exile, pay life, behold, reveal, tap, choose a creature type,
//     …), which a cast that succeeded has paid;
//   - an optional additional cost the card or a permanent offered and the
//     caster chose (PaidCost.OptionalCosts / GrantedOptional: kicker,
//     multikicker, buyback, entwine, casualty, bargain, squad, offspring,
//     …), and gift (CR 702.174a), which is recorded apart;
//   - splice (CR 702.47) and conspire (CR 702.78a), paid through their own
//     parameters;
//   - a Spree bullet's cost (CR 702.172a) and escalate's cost for each mode
//     beyond the first (CR 702.120a);
//   - the commander tax (CR 903.8: "This additional cost is informally known
//     as the 'commander tax'"), when it was more than nothing.
//
// A cost increase ("costs {1} more") is not an additional cost (CR 601.2f
// lists them apart), nor is an alternative cost.

// castPaidAdditionalCostLocked reports whether the cast of `cardID` that is
// about to be announced paid an additional cost. `card` is the card as it
// was cast and `params` its announcement.
//
// Caller must hold g.mu.
func (g *Game) castPaidAdditionalCostLocked(playerID, cardID uuid.UUID, card Card, params CastSpellParams, modeSpec *ModeSpec) bool {
	if ac := CatalogAdditionalCost(CatalogKey(card)); ac != nil && !reflect.DeepEqual(*ac, AdditionalCost{}) {
		return true
	}
	if item := g.StackMeta[cardID]; item != nil {
		paid := item.Paid
		if len(paid.OptionalCosts) > 0 || len(paid.GrantedOptional) > 0 || paid.GiftOpponent != uuid.Nil {
			return true
		}
	}
	if len(params.OptionalCosts) > 0 || len(params.Splices) > 0 || len(params.ConspireIDs) > 0 {
		return true
	}
	if modeSpec != nil {
		for _, m := range params.Modes {
			if m >= 0 && m < len(modeSpec.Options) && modeSpec.Options[m].Cost != "" {
				return true
			}
		}
		if modeSpec.Escalate != nil && len(params.Modes) > 1 {
			return true
		}
	}
	if params.FromZone == "command" {
		// The cast has already been counted (CommanderCasts), so the
		// tax this cast paid is for the casts before it.
		if p := g.playerByIDLocked(playerID); p != nil && p.CommanderCasts[cardID] > 1 {
			return true
		}
	}
	return false
}
