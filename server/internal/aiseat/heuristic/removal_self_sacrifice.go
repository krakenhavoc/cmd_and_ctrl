package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// removal_self_sacrifice.go is #10416, #10371's sibling, read under
// Config.PriceWastedTargets: a cast's pick at an opponent's creature that
// can sacrifice itself in response removes nothing its controller would
// not give up anyway.
//
// cardTargetValue prices the creature as removed. But a creature with an
// instant-speed "Sacrifice this" row its controller can pay for now is
// cashed in on the stack: the removal is countered on resolution for want
// of a target (CR 608.2b), the controller gets the row's effect, and the
// bot is a card down. In 12 Oathbreaker games (data198) it happened three
// times: Path to Exile at an attacking Sakura-Tribe Elder (seed 19850102,
// turn 11), Bite Down and Lightning Bolt at Ranger-Captain of Eos (19850102
// turn 15, 19850001 turn 22). Each time the bot had another pick or could
// pass.
//
// It reads public information only, as removal_saver.go does: the row's
// costs, the mana its controller has open (openManaOf) and, when the wire
// carries them, the row's legal targets. A row with any other cost (a
// discard, an exile, a crew, energy, loyalty) is left alone, and so is one
// whose timing is closed. A tapped or summoning-sick creature still pays a
// row with no {T}.
//
// bot393 (Config.WasteAtSelfSacrifice): only a row its controller would
// cash in anyway counts, one whose purpose is not a defence. A row that
// declares protect, survive or sac_outlet (Whisperwood Elemental's
// "Sacrifice this creature: … gain 'When this creature dies, manifest
// …'", an answer to a sweep) does nothing for its controller against one
// removal: sacrificed in response, the creature is gone all the same, so
// the removal still takes it. Counting it as waste cost the suite's
// removal-timing-975d1fb8-1772-s2, where Swords to Plowshares at
// Whisperwood is the price the hold keeps. Sakura-Tribe Elder's row
// declares a land (value): that sacrifice is the card's point, and the
// removal takes nothing its controller would not give up.

// selfSacrificeDodges reports whether target c of a cast is an opponent's
// creature with a "Sacrifice this" row its controller can activate now in
// response.
func (p *Policy) selfSacrificeDodges(st *state, c *protocol.CardView) bool {
	if c == nil || !isCreature(c) || c.Controller == st.me || st.mate(c.Controller) || c.Unimplemented {
		return false
	}
	for i := range c.ActivatedAbilities {
		if selfSacrificeRowUsable(st, c, &c.ActivatedAbilities[i]) {
			return true
		}
	}
	return false
}

// selfSacrificeRowUsable reports whether ab, a row of c, sacrifices c at
// instant speed for costs its controller can pay now: mana it has open, a
// {T} of an untapped c, and life it has.
func selfSacrificeRowUsable(st *state, c *protocol.CardView, ab *protocol.ActivatedAbilityView) bool {
	if !ab.SacrificeSelf || ab.SorcerySpeed || ab.CantActivate != "" || ab.TimingClosed || ab.ConditionUnmet ||
		ab.Exhausted || ab.OnceUsed || ab.LoyaltyCost != nil || ab.Activator != "" {
		return false
	}
	if ab.EnergyCost > 0 || ab.EnergyCostX || ab.LifeCostX || ab.MillCost > 0 || ab.CrewCost > 0 || ab.Saddle ||
		ab.DiscardSelf || ab.ExileSelf || ab.ReturnSelf || ab.BottomSelf || ab.GraveyardSelf ||
		ab.DiscardCostN > 0 || ab.RevealCostN > 0 || ab.RevealHandCost || ab.TopCostN > 0 || ab.LibraryExileCostN > 0 ||
		ab.ExileCostN > 0 || ab.ReturnLabel != "" || ab.ExilePermanentLabel != "" || ab.UnattachLabel != "" ||
		ab.Blight > 0 || ab.BlightX || ab.Waterbend != nil || ab.TapOthersLabel != "" || ab.DemandsX || ab.SacrificeLabel != "" {
		return false
	}
	if pv := ab.Purpose; pv.Declares("protect") || pv.Declares("survive") || pv.Declares("sac_outlet") {
		return false
	}
	if ab.TapCost && (c.Tapped || (c.SummoningSick && !hasKeyword(c, "haste"))) {
		return false
	}
	if ab.ManaCost != "" && manaValue(ab.ManaCost, 0) > st.openManaOf(c.Controller) {
		return false
	}
	if ab.LifeCost > 0 {
		if s := st.seatByID(c.Controller); s == nil || s.Life <= ab.LifeCost {
			return false
		}
	}
	if ab.TargetMode != "" && ab.LegalTargets != nil && len(ab.LegalTargets.Cards) == 0 && len(ab.LegalTargets.Players) == 0 {
		return false
	}
	return true
}
