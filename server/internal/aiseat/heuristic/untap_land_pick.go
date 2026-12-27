package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_land_pick.go is Config.UntapPickByMana (#8008): an activation of
// the bot's own that untaps the land it targets ("Untap it", Nissa, Who
// Shakes the World's +1) prefers, among its otherwise equal picks, the
// tapped land whose next tap makes the most mana, and above all one whose
// mana casts a card in hand the bot's open mana does not.
//
// judged66, seed 6666206 (game 429ad12d, seq 1824, round 13): with all
// five lands tapped and Llanowar Loamspeaker ({1}{G}) in hand, every land
// target of Nissa's +1 was priced +1.30, so the first listed, Command
// Tower, was untapped. Its one mana cast nothing. Canopy Vista is a
// Forest, so under Nissa's static it taps for {G}{G} (the view's
// `trigger_adds`) and casts the Loamspeaker.
//
// The bonus only orders the picks: a hundredth per mana, and a twentieth
// more for the cast the mana opens, both far below any priced difference.

const (
	// untapPickManaStep is what one mana of an untapped pick adds.
	untapPickManaStep = 0.01
	// untapPickCastStep is what a pick whose mana casts a card in hand,
	// with the bot's open mana, adds over one that casts nothing more.
	untapPickCastStep = 0.05
)

// untapsItsTarget reports whether an ability label untaps the land it
// targets: "untap it" after a land target, or "untap target land".
func untapsItsTarget(label string) bool {
	l := strings.ToLower(label)
	return strings.Contains(l, "untap target land") ||
		(strings.Contains(l, "untap it") && strings.Contains(l, "target") && strings.Contains(l, "land"))
}

// untapLandPickBonus is the tie-break m earns for the bot's own tapped
// lands it untaps. Zero with the switch off, for another kind of move or
// row, and for a land that is untapped or not the bot's.
func (p *Policy) untapLandPickBonus(st *state, m legal.Move) float64 {
	if !p.cfg.UntapPickByMana || m.Kind != legal.KindActivate || st.view == nil {
		return 0
	}
	cp := decode[activateParams](m.Params)
	src := st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me || len(cp.Targets) == 0 {
		return 0
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !(untapsItsTarget(row.Label) || (p.cfg.UntapLandsOrderTapped && untapLandsLabel(row.Label))) {
		return 0
	}
	mana := 0
	for _, t := range cp.Targets {
		c := st.bf[t.ID]
		if t.Kind == "player" || c == nil || !isLand(c) || c.Controller != st.me || !c.Tapped {
			continue
		}
		mana += nextTapMana(c)
	}
	if mana == 0 {
		return 0
	}
	v := untapPickManaStep * float64(mana)
	open := st.openManaOf(st.me)
	if st.biggestOtherCastWithin(open+mana, "") > st.biggestOtherCastWithin(open, "") {
		v += untapPickCastStep
	}
	return v
}

// nextTapMana is the most mana one tap of land c makes: its best
// repeatable mana ability, plus what tapping it for that ability would
// also add through triggered mana abilities (CR 605.1b, `trigger_adds`).
func nextTapMana(c *protocol.CardView) int {
	best := repeatableMana(c)
	for i := range c.ManaAbilities {
		ab := &c.ManaAbilities[i]
		if !ab.TapCost || ab.SacrificeCost || ab.ExileSelf || ab.AddsNoMana || ab.TriggerAdds == "" {
			continue
		}
		if n := manaAmount(ab.Produced) - manaValue(ab.ManaCost, 0) + manaAmount(ab.TriggerAdds); n > best {
			best = n
		}
	}
	return best
}
