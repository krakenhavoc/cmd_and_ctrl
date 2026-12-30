package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// cast_counter_mana.go — #7811: a mana permanent whose mana is the
// charge counters its cast puts on it.
//
// Everflowing Chalice ("Multikicker {2}. This artifact enters with a
// charge counter on it for each time it was kicked. {T}: Add {C} for
// each charge counter on this artifact") publishes no `produced` on its
// row, which is computed off the source's counters, and off the
// battlefield the server cannot say what it adds (produces_now is only
// stamped where the row reads the board). repeatableMana then reads one
// mana for the card in hand whatever the cast pays, so an unkicked
// Chalice, which enters with no counters and makes nothing, was priced
// as the kicked one at two less mana: 3 of 3 casts in bot59's games
// paid no kicker (seeds 5959100, 5959105, 5959204).
//
// The purpose now says how many counters the cast puts on it
// (entry_counters' amount_per_kick, beside amount_is_x). A tapped row
// with no published output on a card whose purpose puts charge counters
// on it from the cast is read as one mana per counter, the only shape
// the catalog builds that way (Everflowing Chalice, Astral Cornucopia).

// castRockMana is the mana a tap of `card` makes once this cast
// resolves, and whether the cast decides it. False with
// Config.RockCountsCastCounters off and for every card whose mana does
// not read counters the cast puts on it; the caller then reads
// repeatableMana as before.
func (p *Policy) castRockMana(card *protocol.CardView, cp castParams) (int, bool) {
	if !p.cfg.RockCountsCastCounters || card == nil || card.Purpose == nil || card.Purpose.EntryCounters == nil {
		return 0, false
	}
	counters, fromCast := 0, false
	for _, e := range *card.Purpose.EntryCounters {
		if e.Kind != "charge" {
			continue
		}
		switch {
		case e.AmountIsX:
			counters += cp.XValue
			fromCast = true
		case e.AmountPerKick > 0:
			counters += e.AmountPerKick * len(cp.OptionalCosts)
			fromCast = true
		default:
			counters += e.Amount
		}
	}
	if !fromCast || !countedManaRow(card) {
		return 0, false
	}
	return counters, true
}

// countedManaRow reports whether card has a repeatable tap row whose
// output the view leaves unsaid: no produced and no produces_now.
func countedManaRow(card *protocol.CardView) bool {
	for i := range card.ManaAbilities {
		ab := &card.ManaAbilities[i]
		if ab.TapCost && !ab.SacrificeCost && !ab.ExileSelf && ab.ManaCost == "" && ab.Produced == "" && ab.ProducesNow == "" {
			return true
		}
	}
	return false
}

// castMana is repeatableMana for the permanent this cast makes. A card
// whose only mana row is one its own grant gives it (Ring of Unity) makes
// that row's mana (granted_mana_cast.go, #9899).
func (p *Policy) castMana(card *protocol.CardView, cp castParams) int {
	if n, ok := p.castRockMana(card, cp); ok {
		return n
	}
	return max(repeatableMana(card), p.grantedManaOnItself(card))
}
