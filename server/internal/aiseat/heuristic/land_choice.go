package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_choice.go holds the which-land rules #6765's judged windows still
// asked for, all on land_order.go's scale.
//
//   - Config.LandDropXSinks: one more mana that raises an X on offer is a
//     play it buys. judged-a4ef6f71-1585-s0 read its turn's mana as idle
//     beside Hydra Broodmaster's {X}{X}{G}, let Stomping Ground enter
//     tapped, and made X=1 where a Mountain made X=2.
//   - Config.LandDropUnlockFirst: an untapped land that buys a play goes
//     before an untapped land that buys none, not only before a tapped
//     one. judged-e4d27b79-262-s2 played Mountain over the Island that
//     cast Stonybrook Banneret.
//   - Config.LandDropSubtypePays: a land with the subtype a landfall row
//     on the battlefield asks for is worth what the row pays.
//     judged-e9cdc226-1088-s3 played Darkmoss Bridge over the Forest that
//     makes Titania, Nature's Force's 5/3.
//   - Config.IdleBounceLand: a bounce land goes now, as an idle tapland
//     does, when it can return a tapped land and no other land on offer
//     buys a play (judged-7b511970-457-s3).
//   - Config.LandDropSpareAbility: once the bot has the mana it wants, a
//     land with an activated ability goes before one with none
//     (judged-e42a20b2-1755-s3's Rogue's Passage over a ninth Island).

const (
	// landDropSpareAbility is LandDropSpareAbility's tie-break: over the
	// colour fit of a basic whose colour is well covered, under a dual's.
	landDropSpareAbility = 0.025
	// landDropSubtypeFirst is added to a land whose subtype a landfall row
	// pays for: the payout now outranks the mana an idle tapland saves.
	landDropSubtypeFirst = 0.25
)

// landRaisesX reports that land untapped raises the X of an X ability or
// spell on offer that is worth making now.
func (p *Policy) landRaisesX(st *state, land *protocol.CardView) bool {
	if !p.cfg.LandDropXSinks || st.seat == nil {
		return false
	}
	before, after := -1, 0
	for _, m := range st.landChoices {
		if m.Kind != legal.KindActivate {
			continue
		}
		cp := decode[activateParams](m.Params)
		if cp.XValue <= 0 {
			continue
		}
		row := rowAt(st.bf[cp.SourceCardID], cp.AbilityIndex)
		if row == nil {
			continue
		}
		cost := row.ManaCost
		if row.ChargedManaCost != nil {
			cost = *row.ChargedManaCost
		}
		per := strings.Count(cost, "{X}")
		if per == 0 {
			continue
		}
		if before < 0 {
			mm := p.landSpendModel(st)
			before = len(st.manaAvailable(mm))
			after = len(st.withUntappedLand(land).manaAvailable(mm))
		}
		base := manaValue(cost, 0)
		if (before-base)/per != cp.XValue || (after-base)/per <= cp.XValue {
			continue
		}
		if v, _ := p.valueOf(st, m); v > p.cfg.PassThreshold {
			return true
		}
	}
	return false
}

// lazyLandOnOffer reports that another untapped land on offer buys no
// play this turn, so the one that does goes first. It only ranks untapped
// lands in hand: with a tapland or a shockland on offer the tempo rules
// decide (judged-085b122c-46-s2 lets Temple Garden in tapped on turn 1),
// and a land offered from another zone may not be there next turn
// (judged-0066d9fe-467-s1's Clifftop Retreat from exile).
func (p *Policy) lazyLandOnOffer(st *state, m legal.Move) bool {
	if !p.cfg.LandDropUnlockFirst {
		return false
	}
	lazy := false
	for _, other := range st.landChoices {
		if other.Kind != legal.KindLand || other.Source == m.Source {
			continue
		}
		alt := st.castSource(decode[castParams](other.Params).InstanceID)
		if alt == nil || !st.inHand(alt.InstanceID) || !p.landEntersUntapped(st, alt) {
			return false
		}
		lazy = lazy || !p.landBuysPlay(st, alt)
	}
	return lazy
}

// inHand reports whether the card with this instance ID is in the bot's
// hand.
func (st *state) inHand(id string) bool {
	hand := st.seatHand()
	for i := range hand {
		if hand[i].InstanceID == id {
			return true
		}
	}
	return false
}

// idleBounceLand reports that bounce land c costs nothing this turn: a
// tapped land is there to return, and no other land on offer buys a play.
func (p *Policy) idleBounceLand(st *state, m legal.Move, c *protocol.CardView) bool {
	if !p.cfg.IdleBounceLand || c.Purpose == nil || !c.Purpose.ReturnsLandOnEntry {
		return false
	}
	tapped := false
	for _, b := range st.bfCards() {
		tapped = tapped || b.Controller == st.me && isLand(b) && b.Tapped
	}
	if !tapped {
		return false
	}
	other := false
	for _, o := range st.landChoices {
		if o.Kind != legal.KindLand || o.Source == m.Source {
			continue
		}
		alt := st.castSource(decode[castParams](o.Params).InstanceID)
		if alt == nil || !p.landEntersUntapped(st, alt) {
			continue
		}
		if p.landBuysPlay(st, alt) {
			return false
		}
		other = true
	}
	return other
}

// landDropExtras is what LandDropSubtypePays and LandDropSpareAbility add
// to land c's ordinary price.
func (p *Policy) landDropExtras(st *state, c *protocol.CardView) float64 {
	var v float64
	if p.cfg.LandDropSubtypePays {
		if pays := st.searchSubtypePayoff(p.cfg, c); pays > 0 {
			v += pays + landDropSubtypeFirst
		}
	}
	if p.cfg.LandDropSpareAbility && hasSpareAbility(c) && p.landEntersUntapped(st, c) {
		if n := st.manaSources(); n >= p.cfg.RampWantCap && !st.handShortOfMana(n) {
			v += landDropSpareAbility
		}
	}
	return v
}

// hasSpareAbility reports whether land c has an activated ability that is
// neither a mana ability nor a search for a land.
func hasSpareAbility(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind == "activated" && (r.Purpose == nil || r.Purpose.Lands == 0) {
			return true
		}
	}
	return false
}
