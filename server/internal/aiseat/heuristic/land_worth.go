package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_worth.go is Config.PriceLandWorth (#7612): one reading of what a
// land is worth to the bot, shared by the prompts that pick one and the
// prompts that give one up.
//
// The colour a hand is short of (search_short_color.go), the Tron price
// (computed_mana.go, copy_land.go) and the entry off the board
// (search_entry_board.go) each existed, and each was read by some prompts
// and not by others. With the switch on:
//
//   - need: a commander's hybrid pips ask for both their colours, since
//     its colour identity is the deck's (CR 903.4), and {C} pips ask for
//     colorless mana, which only a {C} source pays (CR 107.4c). Cultivate
//     beside Kaust, Eyes of the Glade ({R/W}{G}) took a sixth green source
//     over the third white one;
//   - mana: a Tron piece counts what it makes beside the bot's lands and
//     what it adds to them (tronExtra, which reads an everything counter's
//     types), on every prompt rather than a library search alone. A row
//     whose mana is restricted counts when a spell the bot holds may
//     spend it (Shrine of the Forsaken Gods);
//   - entry: a land that goes to the hand is read off the board and the
//     hand, a reveal land (Foreboding Ruins) too (landEntry), and off the
//     bot's own turn a land unlocks only what can be cast then;
//   - giving up: a mana rock or a mana creature is priced by its colours
//     and as the mana source it is, as a land is. Korvold gave up Boros
//     Signet, the one red and white source, before a second Forest;
//   - hideaway: a hidden land is a land played later, so the one that
//     makes the colours the hand asks for is hidden.

// colorless is the {C} symbol, a kind of mana beside the five colours.
const colorless = "C"

// landNeed is searchColorNeed, with the commander's hybrid pips and the
// {C} pips of every card the bot needs under PriceLandWorth.
func (st *state) landNeed(cfg Config) map[string]int {
	need := st.searchColorNeed()
	if !cfg.PriceLandWorth || st.seat == nil {
		return need
	}
	for i := range st.seat.Hand.Cards {
		need[colorless] += colorlessPips(st.seat.Hand.Cards[i].ManaCost)
	}
	commander := func(c *protocol.CardView) {
		need[colorless] += colorlessPips(c.ManaCost)
		for k, n := range hybridPips(c.ManaCost) {
			need[k] += n
		}
	}
	for i := range st.seat.Command.Cards {
		commander(&st.seat.Command.Cards[i])
	}
	for _, b := range st.bfCards() {
		if b.Controller == st.me && b.IsCommander {
			commander(b)
		}
	}
	return need
}

// landPipsMax is searchColorPipsMax, with {C} under PriceLandWorth. A
// hybrid pip is left out: either colour pays it.
func (st *state) landPipsMax(cfg Config) map[string]int {
	most := st.searchColorPipsMax()
	if !cfg.PriceLandWorth || st.seat == nil {
		return most
	}
	note := func(c *protocol.CardView) {
		most[colorless] = max(most[colorless], colorlessPips(c.ManaCost))
	}
	for i := range st.seat.Hand.Cards {
		note(&st.seat.Hand.Cards[i])
	}
	for i := range st.seat.Command.Cards {
		note(&st.seat.Command.Cards[i])
	}
	return most
}

// landMakes is producedColors, with {C} under PriceLandWorth when need
// asks for it.
func landMakes(cfg Config, need map[string]int, c *protocol.CardView) map[string]bool {
	out := producedColors(c)
	if cfg.PriceLandWorth && need[colorless] > 0 && makesColorless(c) {
		out[colorless] = true
	}
	return out
}

// landSources is searchColorSources, with the bot's {C} sources under
// PriceLandWorth.
func (st *state) landSources(cfg Config, picked *protocol.CardView) map[string]int {
	have := st.searchColorSources(picked)
	if !cfg.PriceLandWorth || st.seat == nil {
		return have
	}
	for _, b := range st.bfCards() {
		if b.Controller == st.me && makesColorless(b) {
			have[colorless]++
		}
	}
	for _, b := range st.searchPicked {
		if makesColorless(b) {
			have[colorless]++
		}
	}
	for i := range st.seat.Hand.Cards {
		h := &st.seat.Hand.Cards[i]
		if isLand(h) && h.InstanceID != picked.InstanceID && makesColorless(h) {
			have[colorless]++
		}
	}
	return have
}

// makesColorless reports whether a repeatable mana row of c adds {C}.
func makesColorless(c *protocol.CardView) bool {
	for i := range c.ManaAbilities {
		ab := &c.ManaAbilities[i]
		if ab.TapCost && !ab.SacrificeCost && !ab.ExileSelf && !ab.AddsNoMana && strings.Contains(ab.Produced+ab.ProducesNow, colorless) {
			return true
		}
	}
	n, _ := tronOutput(c)
	return n > 0
}

// colorlessPips counts the {C} symbols of a mana cost.
func colorlessPips(cost string) int {
	return strings.Count(cost, "{C}")
}

// hybridPips is, per colour, the hybrid symbols of a mana cost that name
// it: {R/W} is one red and one white, {2/W} one white.
func hybridPips(cost string) map[string]int {
	out := map[string]int{}
	for _, sym := range strings.Split(cost, "{") {
		sym, _, _ = strings.Cut(sym, "}")
		parts := strings.Split(sym, "/")
		if len(parts) < 2 {
			continue
		}
		for _, k := range parts {
			switch k {
			case "W", "U", "B", "R", "G":
				out[k]++
			}
		}
	}
	return out
}

// landExtraMana is what a land the bot would take makes past its first
// mana. With PriceLandWorth off it is searchComputedMana.
//
// A fixed output of two or more with no restriction still counts as one:
// such a land nearly always pays for it in a way a prompt's option does
// not show (Lotus Field's two lands, a karoo's return).
func (p *Policy) landExtraMana(st *state, c *protocol.CardView) float64 {
	v := p.searchComputedMana(st, c)
	if !p.cfg.PriceLandWorth || !p.cfg.ReadComputedMana || c == nil || !isLand(c) {
		return v
	}
	if n, ok := st.tronExtra(c); ok {
		return max(v, float64(n)*st.w.ManaSource)
	}
	extra := 0
	for i := range c.ManaAbilities {
		ab := &c.ManaAbilities[i]
		if len(ab.Restrictions) == 0 || ab.Produced == "" || !ab.TapCost || ab.SacrificeCost || ab.ExileSelf ||
			ab.AddsNoMana || ab.ConditionUnmet || ab.LifeCost > 0 || !st.holdsSpellFor(ab.Restrictions) {
			continue
		}
		extra = max(extra, manaAmount(ab.Produced)-manaValue(ab.ManaCost, 0)-1)
	}
	mana := st.w.ManaSource
	if st.manaSources() >= p.cfg.RampWantCap {
		mana *= lateLandShare
	}
	return max(v, float64(extra)*mana)
}

// holdsSpellFor reports whether a nonland card in the bot's hand or
// command zone may be cast with mana under restrictions.
func (st *state) holdsSpellFor(restrictions []string) bool {
	if st.seat == nil {
		return false
	}
	admits := func(zone string) func(protocol.CardView) bool {
		return func(c protocol.CardView) bool {
			return !isLand(&c) && protocol.ManaRestrictionsAdmitCastAs(restrictions, &c, zone, c.ActiveFace, 0)
		}
	}
	return slices.ContainsFunc(st.seat.Hand.Cards, admits("hand")) || slices.ContainsFunc(st.seat.Command.Cards, admits("command"))
}

// takenLandsMana is landExtraMana over the lands a pick from the bot's
// own library puts into its hand or onto the battlefield. Zero with
// PriceLandWorth off and for a pick that puts them anywhere else.
func (p *Policy) takenLandsMana(st *state, ch *protocol.PendingChoiceView, named []string) float64 {
	if !p.cfg.PriceLandWorth || ch == nil || !intoYourHand(ch) && !strings.Contains(strings.ToLower(ch.Reason), "onto the battlefield") {
		return 0
	}
	var v float64
	for i := range ch.Options {
		if c := &ch.Options[i]; isLand(c) && slices.Contains(named, c.InstanceID) {
			v += p.landExtraMana(st, c)
		}
	}
	return v
}

// castableOffTurn reports whether c can be cast at instant speed.
func castableOffTurn(c *protocol.CardView) bool {
	return isType(c, "instant") || hasKeyword(c, "flash")
}

// revealLandEntry is a reveal land's entry (Foreboding Ruins): untapped
// while the bot's hand holds another card of one of the land types it
// asks to see. ok is false for any other land and with the switch off.
func (p *Policy) revealLandEntry(st *state, c *protocol.CardView) (string, bool) {
	types := strings.Fields(c.Purpose.LandEntryRevealsLandTypes)
	if !p.cfg.PriceLandWorth || len(types) == 0 || st.seat == nil {
		return "", false
	}
	for i := range st.seat.Hand.Cards {
		h := &st.seat.Hand.Cards[i]
		if h.InstanceID == c.InstanceID || !isLand(h) {
			continue
		}
		for _, t := range types {
			if typeLineWord(h.TypeLine, t) {
				return "untapped", true
			}
		}
	}
	return "tapped", true
}

// putLandMana is landExtraMana for a land put onto the battlefield from
// the hand, zero with PriceLandWorth off.
func (p *Policy) putLandMana(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PriceLandWorth {
		return 0
	}
	return p.landExtraMana(st, c)
}
