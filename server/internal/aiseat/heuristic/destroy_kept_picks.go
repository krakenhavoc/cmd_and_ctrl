package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// destroy_kept_picks.go is #8222's Config.DestroySeesKeptPicks: a
// destroy pick is worth no more than what its controller pays to keep
// the creature.
//
// bot120's audit (72 four-seat precon games on roll-up 90) had the bot
// aim four destroys at Yahenni, Undying Partisan, whose "Sacrifice
// another creature: Yahenni gains indestructible until end of turn"
// costs no mana. Pongify at a 12/12 (seed 12012002 R8), Withering Torment
// at the same Yahenni at 4 life (R10), Curtains' Call at Edgar Markov and
// Yahenni over Edgar and a Vampire (12012004 R9), and Infernal Grasp at a
// 19/19 over a Creeping Bloodsucker (12012006 R6). Each time Yahenni's
// controller sacrificed a creature and kept it, and that seat won all
// three games. Stroke of Midnight at Enduring Curiosity (12015000 R14)
// took only its body: it comes back as an enchantment.
//
// The bot already reads those saves when it blocks (block_saves.go,
// killSaveCap; block_returns.go; block_dies_rows.go) and when it sweeps
// (sweep_saves.go). wastedTargetsValue discounted only a pick that
// already has indestructible. With the switch, a cast's plain pick
// (plainPick: no damage, pump or other clause that prices it) at an
// opposing creature, of a spell that does not declare that it exiles or
// bounces, keeps at most:
//
//   - the cheapest free save of it (freeSaveCost: a `survive` row with a
//     Saves class on another of its controller's permanents, for no mana,
//     or the creature's own free row and its cheapest fodder);
//   - IndestructibleShare of its price when it returns to the battlefield
//     by itself (returnsByItself: Bloodghast);
//   - its price less what it comes back as when it returns as a
//     noncreature permanent (returnsAsNoncreature: Enduring Curiosity).
//
// The rest is waste, subtracted beside wastedTargetsValue's. An exile or
// a bounce takes the creature whatever it has (CR 702.12b names only
// destroy and lethal damage), so it keeps the whole price, and the bot's
// Path to Exile goes where its Terminate would be wasted. A save that
// costs mana is the trick risk, as for a block. Off (BaselineConfig and
// `heuristic-without:DestroySeesKeptPicks`) a destroy pick is priced as
// before.

// keptPicksWaste is how much of a cast's target price its destroy picks
// lose to what their controllers keep, for the caller to subtract.
func (p *Policy) keptPicksWaste(st *state, card *protocol.CardView, cp castParams, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) float64 {
	if !p.cfg.DestroySeesKeptPicks || card == nil || isPermanentSpell(card) || len(targets) == 0 {
		return 0
	}
	if castRemovesByExile(card, cp) || card.Purpose != nil && card.Purpose.RemovesByBounce {
		return 0
	}
	var waste float64
	seen := make(map[string]bool, len(targets))
	for _, t := range targets {
		if t.Kind != "card" || seen[t.ID] || !plainPick(entryOf(t)) || p.fightBulletPick(card, cp, t) || p.modeBounces(card, cp, t) {
			continue
		}
		seen[t.ID] = true
		c := st.bf[t.ID]
		if c == nil || c.Controller == st.me || !isCreature(c) || hasKeyword(c, "indestructible") {
			// An indestructible pick is wastedTargetsValue's.
			continue
		}
		if st.ownSpellTakes(p.cfg, t.ID) {
			continue
		}
		v := st.cardTargetValue(p.cfg, t.ID)
		if v <= 0 {
			continue
		}
		waste += v - p.keptPickPrice(st, c, v)
	}
	return waste
}

// keptPickPrice is what a destroy of opposing creature c, priced v,
// still takes from its controller.
func (p *Policy) keptPickPrice(st *state, c *protocol.CardView, v float64) float64 {
	keep := v
	if cost, ok := p.freeSaveCost(st, c, true); ok {
		keep = min(keep, cost)
	}
	// #8665 (death_returns.go): undying and persist too, and #8667
	// (kill_shields.go) a shield the destroy only takes.
	if returnsAfterDeathFor(p.cfg, c) || p.cfg.RemovalSeesShields && killShielded(c) {
		keep = min(keep, indestructibleShare*v)
	} else if returnsAsNoncreature(c) {
		keep = min(keep, max(0, v-st.w.utilityPermanentValue(c)))
	}
	return max(0, keep)
}
