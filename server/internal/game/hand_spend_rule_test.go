package game

import (
	"testing"

	"github.com/google/uuid"
)

// S82 seam S8-09 (#6479): a hand permission that only widens payment
// (Five-Finger Discount) applies to every claim, and one that names a
// price still applies only to its own claim.
func TestHandSpendRuleAppliesToEveryClaim(t *testing.T) {
	me := uuid.New()
	spend := &CastPermission{Player: me, Zone: ZoneHand, Scope: ScopeCards, AnyColor: true}
	if !spend.HandSpendRule() {
		t.Fatal("an any-colour hand grant over one card is a spend rule")
	}
	if spend.ForClaim(nil) != spend || spend.ForClaim(&AlternativeCost{Key: "evoke"}) != spend {
		t.Error("a spend rule narrowed away from a claim")
	}
	priced := &CastPermission{Player: me, Zone: ZoneHand, Scope: ScopeCards, AnyColor: true, AltCostKey: GrantedAltCostWarp, Cost: "{0}"}
	if priced.HandSpendRule() || priced.ForClaim(nil) != nil {
		t.Error("a priced hand grant became a spend rule")
	}
	foreign := &CastPermission{Player: me, Zone: ZoneHand, Scope: ScopeCards, AnyColor: true, ZoneOwner: uuid.New()}
	if foreign.HandSpendRule() {
		t.Error("a grant over another player's hand is a spend rule")
	}
	plain := &CastPermission{Player: me, Zone: ZoneHand, Scope: ScopeCards}
	if plain.HandSpendRule() {
		t.Error("a grant that widens nothing is a spend rule")
	}
}
