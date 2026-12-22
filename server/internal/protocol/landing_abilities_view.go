package protocol

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// landing_abilities_view.go is `landing_abilities` (#6715, ADR 0126 §6
// amendment of 2026-12-22): the removal a planeswalker card can use the
// turn it lands. Bot data; the client does not read it.
//
// A walker's loyalty abilities are priced once it is on the battlefield,
// off their legal targets. The cast has none, so a seat deciding what to
// cast could not tell a walker that answers the board from one that does
// not.

// LandingAbilityView is one loyalty ability that removes a single target,
// which the walker's starting loyalty can pay for.
type LandingAbilityView struct {
	// LoyaltyCost is the signed cost: -3 for "−3:", 1 for "+1:".
	LoyaltyCost int `json:"loyalty_cost"`
	// Destroys, Exiles and Damage are the row's declared removal
	// (game.Purpose.DestroysTarget, RemovesByExile, a target's Damage).
	Destroys bool `json:"destroys,omitempty"`
	Exiles   bool `json:"exiles,omitempty"`
	Damage   int  `json:"damage,omitempty"`
	// Targets is the permanents it could target if the walker were on the
	// battlefield now. Never empty.
	Targets []string `json:"targets"`
}

// landingAbilitiesOf lists the removal live could use on landing under
// the caster's control. Nil for a card that is not a planeswalker.
func landingAbilitiesOf(g *game.Game, src game.TargetSource, live game.Card) []LandingAbilityView {
	if !live.IsPlaneswalker() {
		return nil
	}
	loyalty := game.StartingLoyaltyForEffect(live)
	var out []LandingAbilityView
	for _, a := range game.ActivatedAbilitiesForCard(live) {
		if a.Cost.Loyalty == nil || a.Targets == nil || loyalty+*a.Cost.Loyalty < 0 || a.Targets.ClauseCount() != 1 {
			continue
		}
		v := LandingAbilityView{LoyaltyCost: *a.Cost.Loyalty, Destroys: a.Purpose.DestroysTarget, Exiles: a.Purpose.RemovesByExile}
		if a.Purpose.Targets != nil {
			for _, t := range *a.Purpose.Targets {
				if t.Slot == 0 {
					v.Damage = t.Damage
				}
			}
		}
		if !v.Destroys && !v.Exiles && v.Damage <= 0 {
			continue
		}
		if v.Targets = cardIDStrings(g.LegalTargetsForEffect(src, a.Targets).Cards); len(v.Targets) > 0 {
			out = append(out, v)
		}
	}
	return out
}
